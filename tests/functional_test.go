package tests

import (
	"net/http"
	"testing"

	"main_queue/gen/serverhttp"
)

func TestFunctionalEnqueue(t *testing.T) {
	runtimeEnv.resetState(t)

	namespace := uniqueNamespace("orders-enqueue")
	runtimeEnv.saveRulesAndWait(t, serverhttp.UpdateRulesRequest{
		Namespace:       namespace,
		PriorityScale:   []string{"low", "medium", "high"},
		DefaultPriority: "medium",
		HeaderRules: map[string]serverhttp.HeaderRule{
			"Source": {
				DefaultPriority: "low",
				ValueToPriority: map[string]string{
					"mobile":  "medium",
					"vip-app": "high",
				},
			},
		},
		Strategy: serverhttp.Strategy{
			StrategyType: serverhttp.MAX,
			HeaderOrder:  []string{"Source"},
		},
	}, map[string]string{"Source": "mobile"}, "medium")

	status, body := runtimeEnv.requestJSON(t, http.MethodPost, "/api/enqueue?namespace="+namespace, map[string]string{
		"Source": "mobile",
	}, map[string]any{
		"order_id": 101,
		"status":   "created",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("enqueue failed: status=%d body=%s", status, string(body))
	}

	var resp serverhttp.MessagesResponse
	status, body = runtimeEnv.requestJSON(t, http.MethodGet, "/api/queue?namespace="+namespace+"&priority=medium&number_of_messages=1", nil, nil, &resp)
	if status != http.StatusOK {
		t.Fatalf("queue failed: status=%d body=%s", status, string(body))
	}

	if len(resp.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(resp.Messages))
	}

	message := resp.Messages[0]
	if message.Namespace != namespace {
		t.Fatalf("unexpected namespace: %q", message.Namespace)
	}
	if message.Priority != "medium" {
		t.Fatalf("unexpected priority: %q", message.Priority)
	}
}

func TestFunctionalGetQueue(t *testing.T) {
	runtimeEnv.resetState(t)

	namespace := uniqueNamespace("orders-queue")
	runtimeEnv.saveRulesAndWait(t, serverhttp.UpdateRulesRequest{
		Namespace:       namespace,
		PriorityScale:   []string{"low", "medium", "high"},
		DefaultPriority: "medium",
		HeaderRules: map[string]serverhttp.HeaderRule{
			"Source": {
				DefaultPriority: "low",
				ValueToPriority: map[string]string{
					"vip-app": "high",
				},
			},
		},
		Strategy: serverhttp.Strategy{
			StrategyType: serverhttp.MAX,
			HeaderOrder:  []string{"Source"},
		},
	}, map[string]string{"Source": "vip-app"}, "high")

	for _, payload := range []map[string]any{
		{"order_id": 201, "status": "created"},
		{"order_id": 202, "status": "paid"},
	} {
		status, body := runtimeEnv.requestJSON(t, http.MethodPost, "/api/enqueue?namespace="+namespace, map[string]string{
			"Source": "vip-app",
		}, payload, nil)
		if status != http.StatusOK {
			t.Fatalf("enqueue failed: status=%d body=%s", status, string(body))
		}
	}

	var resp serverhttp.MessagesResponse
	status, body := runtimeEnv.requestJSON(t, http.MethodGet, "/api/queue?namespace="+namespace+"&priority=high&number_of_messages=2", nil, nil, &resp)
	if status != http.StatusOK {
		t.Fatalf("queue failed: status=%d body=%s", status, string(body))
	}

	if len(resp.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(resp.Messages))
	}

	for _, message := range resp.Messages {
		if message.Namespace != namespace {
			t.Fatalf("unexpected namespace: %q", message.Namespace)
		}
		if message.Priority != "high" {
			t.Fatalf("unexpected priority: %q", message.Priority)
		}
		if message.Id.String() == "" {
			t.Fatal("message id is empty")
		}
		if message.Payload == nil {
			t.Fatal("message payload is empty")
		}
	}
}

func TestFunctionalAck(t *testing.T) {
	runtimeEnv.resetState(t)

	namespace := uniqueNamespace("orders-ack")
	runtimeEnv.saveRulesAndWait(t, serverhttp.UpdateRulesRequest{
		Namespace:       namespace,
		PriorityScale:   []string{"low", "medium", "high"},
		DefaultPriority: "medium",
		HeaderRules: map[string]serverhttp.HeaderRule{
			"Source": {
				DefaultPriority: "low",
				ValueToPriority: map[string]string{
					"vip-app": "high",
				},
			},
		},
		Strategy: serverhttp.Strategy{
			StrategyType: serverhttp.MAX,
			HeaderOrder:  []string{"Source"},
		},
	}, map[string]string{"Source": "vip-app"}, "high")

	status, body := runtimeEnv.requestJSON(t, http.MethodPost, "/api/enqueue?namespace="+namespace, map[string]string{
		"Source": "vip-app",
	}, map[string]any{
		"order_id": 301,
		"status":   "created",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("enqueue failed: status=%d body=%s", status, string(body))
	}

	var queueResp serverhttp.MessagesResponse
	status, body = runtimeEnv.requestJSON(t, http.MethodGet, "/api/queue?namespace="+namespace+"&priority=high&number_of_messages=1", nil, nil, &queueResp)
	if status != http.StatusOK {
		t.Fatalf("queue failed: status=%d body=%s", status, string(body))
	}
	if len(queueResp.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(queueResp.Messages))
	}

	status, body = runtimeEnv.requestJSON(t, http.MethodPost, "/api/ack", nil, []string{queueResp.Messages[0].Id.String()}, nil)
	if status != http.StatusOK {
		t.Fatalf("ack failed: status=%d body=%s", status, string(body))
	}

	status, body = runtimeEnv.requestJSON(t, http.MethodGet, "/api/queue?namespace="+namespace+"&priority=high&number_of_messages=1", nil, nil, &queueResp)
	if status != http.StatusOK {
		t.Fatalf("queue after ack failed: status=%d body=%s", status, string(body))
	}
	if len(queueResp.Messages) != 0 {
		t.Fatalf("expected no messages after ack, got %d", len(queueResp.Messages))
	}
}

func TestFunctionalEnqueueWithoutNamespace(t *testing.T) {
	runtimeEnv.resetState(t)

	status, _ := runtimeEnv.requestJSON(t, http.MethodPost, "/api/enqueue", nil, map[string]any{
		"order_id": 102,
		"status":   "created",
	}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", status)
	}

	if count := runtimeEnv.countMessages(t, "active"); count != 0 {
		t.Fatalf("expected no active messages, got %d", count)
	}
}

func TestFunctionalGetQueueInvalidNumberOfMessages(t *testing.T) {
	runtimeEnv.resetState(t)

	status, _ := runtimeEnv.requestJSON(t, http.MethodGet, "/api/queue?namespace=orders&priority=high&number_of_messages=0", nil, nil, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", status)
	}

	if count := runtimeEnv.countMessages(t, "pending"); count != 0 {
		t.Fatalf("expected no pending messages, got %d", count)
	}
}

func TestFunctionalAckInvalidUUID(t *testing.T) {
	runtimeEnv.resetState(t)

	namespace := uniqueNamespace("orders-ack-invalid")
	runtimeEnv.saveRulesAndWait(t, serverhttp.UpdateRulesRequest{
		Namespace:       namespace,
		PriorityScale:   []string{"low", "medium", "high"},
		DefaultPriority: "medium",
		HeaderRules: map[string]serverhttp.HeaderRule{
			"Source": {
				DefaultPriority: "low",
				ValueToPriority: map[string]string{
					"vip-app": "high",
				},
			},
		},
		Strategy: serverhttp.Strategy{
			StrategyType: serverhttp.MAX,
			HeaderOrder:  []string{"Source"},
		},
	}, map[string]string{"Source": "vip-app"}, "high")

	status, body := runtimeEnv.requestJSON(t, http.MethodPost, "/api/enqueue?namespace="+namespace, map[string]string{
		"Source": "vip-app",
	}, map[string]any{
		"order_id": 302,
		"status":   "created",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("enqueue failed: status=%d body=%s", status, string(body))
	}

	var queueResp serverhttp.MessagesResponse
	status, body = runtimeEnv.requestJSON(t, http.MethodGet, "/api/queue?namespace="+namespace+"&priority=high&number_of_messages=1", nil, nil, &queueResp)
	if status != http.StatusOK {
		t.Fatalf("queue failed: status=%d body=%s", status, string(body))
	}
	if len(queueResp.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(queueResp.Messages))
	}

	status, _ = runtimeEnv.requestJSON(t, http.MethodPost, "/api/ack", nil, []string{"invalid-uuid"}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", status)
	}

	if count := runtimeEnv.countMessages(t, "pending"); count != 1 {
		t.Fatalf("expected 1 pending message after invalid ack, got %d", count)
	}
}

func TestFunctionalPriorityStrategies(t *testing.T) {
	runtimeEnv.resetState(t)

	testCases := []struct {
		name             string
		strategyType     serverhttp.StrategyStrategyType
		expectedPriority string
	}{
		{
			name:             "MAX",
			strategyType:     serverhttp.MAX,
			expectedPriority: "high",
		},
		{
			name:             "MIN",
			strategyType:     serverhttp.MIN,
			expectedPriority: "medium",
		},
		{
			name:             "FIRSTMATCH",
			strategyType:     serverhttp.FIRSTMATCH,
			expectedPriority: "medium",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			namespace := uniqueNamespace("orders-priority")
			runtimeEnv.saveRulesAndWait(t, serverhttp.UpdateRulesRequest{
				Namespace:       namespace,
				PriorityScale:   []string{"low", "medium", "high"},
				DefaultPriority: "low",
				HeaderRules: map[string]serverhttp.HeaderRule{
					"Source": {
						DefaultPriority: "low",
						ValueToPriority: map[string]string{
							"mobile": "medium",
						},
					},
					"Type": {
						DefaultPriority: "low",
						ValueToPriority: map[string]string{
							"vip": "high",
						},
					},
				},
				Strategy: serverhttp.Strategy{
					StrategyType: tc.strategyType,
					HeaderOrder:  []string{"Source", "Type"},
				},
			}, map[string]string{
				"Source": "mobile",
				"Type":   "vip",
			}, tc.expectedPriority)

			var resp serverhttp.GetPriorityResponse
			status, body := runtimeEnv.requestJSON(t, http.MethodPost, "/api/priority", nil, serverhttp.GetPriorityRequest{
				Namespace: namespace,
				Headers: map[string]string{
					"Source": "mobile",
					"Type":   "vip",
				},
			}, &resp)
			if status != http.StatusOK {
				t.Fatalf("priority failed: status=%d body=%s", status, string(body))
			}
			if resp.Priority != tc.expectedPriority {
				t.Fatalf("expected priority %q, got %q", tc.expectedPriority, resp.Priority)
			}
		})
	}
}
