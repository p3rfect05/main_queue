package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"main_queue/gen/serverhttp"
	"main_queue/internal/dto"
	"main_queue/internal/logger"
	"main_queue/internal/repository/inmemory"
	pgrepo "main_queue/internal/repository/postgres"
	"main_queue/internal/service/priority_service"
	"main_queue/internal/service/queue_service"
	"main_queue/internal/service/rules_service"
	"main_queue/internal/transport/httptransport"
	"main_queue/internal/transport/httptransport/ack_entry"
	"main_queue/internal/transport/httptransport/get_priority"
	"main_queue/internal/transport/httptransport/get_queue"
	"main_queue/internal/transport/httptransport/get_rules"
	"main_queue/internal/transport/httptransport/post_queue"
	"main_queue/internal/transport/httptransport/update_rules"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
)

const (
	testRequestTimeout = 5 * time.Second
	rulesSyncTimeout   = 3 * time.Second
)

var runtimeEnv *testRuntime

type testRuntime struct {
	ctx       context.Context
	cancel    context.CancelFunc
	container testcontainers.Container
	db        *pgxpool.Pool
	server    *httptest.Server
	client    *http.Client
}

func TestMain(m *testing.M) {
	ctx := context.Background()

	rt, err := newTestRuntime(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "test runtime init failed: %v\n", err)
		os.Exit(1)
	}

	runtimeEnv = rt

	code := m.Run()

	if err := runtimeEnv.close(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "test runtime shutdown failed: %v\n", err)
		code = 1
	}

	os.Exit(code)
}

func newTestRuntime(parent context.Context) (*testRuntime, error) {
	ctx, cancel := context.WithCancel(parent)

	container, err := tcpostgres.Run(
		ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("main_queue"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("start postgres container: %w", err)
	}

	connString, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		cancel()
		_ = container.Terminate(context.Background())
		return nil, fmt.Errorf("build postgres connection string: %w", err)
	}

	db, err := pgxpool.New(ctx, connString)
	if err != nil {
		cancel()
		_ = container.Terminate(context.Background())
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}

	if err := db.Ping(ctx); err != nil {
		cancel()
		db.Close()
		_ = container.Terminate(context.Background())
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if err := applyMigrations(ctx, db); err != nil {
		cancel()
		db.Close()
		_ = container.Terminate(context.Background())
		return nil, fmt.Errorf("apply migrations: %w", err)
	}

	storage := pgrepo.NewStorage(db)
	rulesService := rules_service.New(storage)
	priorityService := priority_service.New(rulesService)
	queueService := queue_service.New(storage, priorityService)

	appCtx := logger.NewContext(ctx, zap.NewNop())
	rulesService.StartUpdatingRules(appCtx, 10*time.Millisecond)
	queueService.StartRequeue(appCtx, 100*time.Millisecond, 100)

	handlers := httptransport.New(
		get_queue.New(queueService),
		post_queue.New(queueService),
		ack_entry.New(queueService),
		get_priority.New(priorityService),
		get_rules.New(rulesService),
		update_rules.New(rulesService),
	)

	server := httptest.NewServer(httptransport.NewServer(handlers))

	return &testRuntime{
		ctx:       ctx,
		cancel:    cancel,
		container: container,
		db:        db,
		server:    server,
		client:    server.Client(),
	}, nil
}

func (r *testRuntime) close() error {
	r.cancel()
	if r.server != nil {
		r.server.Close()
	}
	if r.db != nil {
		r.db.Close()
	}
	if r.container != nil {
		if err := r.container.Terminate(context.Background()); err != nil {
			return fmt.Errorf("terminate postgres container: %w", err)
		}
	}
	return nil
}

func (r *testRuntime) resetState(t *testing.T) {
	t.Helper()

	ctx, cancel := context.WithTimeout(r.ctx, testRequestTimeout)
	defer cancel()

	if _, err := r.db.Exec(ctx, "TRUNCATE TABLE payloads, messages, rules RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}

	inmemory.SetRulesOfNamespace(map[string]dto.NamespaceRules{})
}

func (r *testRuntime) requestJSON(
	t *testing.T,
	method string,
	path string,
	headers map[string]string,
	body any,
	out any,
) (int, []byte) {
	t.Helper()

	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		payload = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(r.ctx, method, r.server.URL+path, payload)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		t.Fatalf("do request %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}

	if out != nil && len(strings.TrimSpace(string(respBody))) > 0 && string(bytes.TrimSpace(respBody)) != "null" {
		if err := json.Unmarshal(respBody, out); err != nil {
			t.Fatalf("unmarshal response body %q: %v", string(respBody), err)
		}
	}

	return resp.StatusCode, respBody
}

func (r *testRuntime) saveRulesAndWait(
	t *testing.T,
	req serverhttp.UpdateRulesRequest,
	probeHeaders map[string]string,
	expectedPriority string,
) {
	t.Helper()

	status, body := r.requestJSON(t, http.MethodPost, "/api/rules", nil, req, nil)
	if status != http.StatusOK {
		t.Fatalf("save rules failed: status=%d body=%s", status, string(body))
	}

	deadline := time.Now().Add(rulesSyncTimeout)
	for time.Now().Before(deadline) {
		var resp serverhttp.GetPriorityResponse
		status, _ = r.requestJSON(t, http.MethodPost, "/api/priority", nil, serverhttp.GetPriorityRequest{
			Namespace: req.Namespace,
			Headers:   probeHeaders,
		}, &resp)
		if status == http.StatusOK && resp.Priority == expectedPriority {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Fatalf("rules for namespace %q were not synced in time", req.Namespace)
}

func (r *testRuntime) countMessages(t *testing.T, state string) int {
	t.Helper()

	ctx, cancel := context.WithTimeout(r.ctx, testRequestTimeout)
	defer cancel()

	var count int
	if err := r.db.QueryRow(ctx, "SELECT count(*) FROM messages WHERE state = $1", state).Scan(&count); err != nil {
		t.Fatalf("count messages in state %q: %v", state, err)
	}

	return count
}

func applyMigrations(ctx context.Context, db *pgxpool.Pool) error {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return fmt.Errorf("resolve current file path")
	}

	repoRoot := filepath.Dir(filepath.Dir(currentFile))
	paths, err := filepath.Glob(filepath.Join(repoRoot, "build", "migrations", "*.up.sql"))
	if err != nil {
		return fmt.Errorf("glob migrations: %w", err)
	}
	if len(paths) == 0 {
		return fmt.Errorf("no migration files found")
	}

	sort.Strings(paths)

	for _, path := range paths {
		migration, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", path, err)
		}

		if _, err := db.Exec(ctx, string(migration)); err != nil {
			return fmt.Errorf("apply migration %s: %w", path, err)
		}
	}

	return nil
}

func uniqueNamespace(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}
