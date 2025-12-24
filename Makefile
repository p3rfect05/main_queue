gen_openapi:
	oapi-codegen -config oapi-codegen.client.yaml docs/external/client-swagger.yaml
	oapi-codegen -config oapi-codegen.server.yaml docs/openapi/server-swagger.yaml


run:  ## Запустить сервис
	bash -c 'set -a; . ./build/local/.env; set +a; go run cmd/api/main.go'


pg_migr:
	migrate create -ext sql -dir build/migrations/postgres/migrations $(name)


pg_migrate_up:
	migrate -path build/migrations/postgres -database "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable&x-multi-statement=true" up