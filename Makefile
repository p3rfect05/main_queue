gen_openapi:
	oapi-codegen -package serverhttp -generate types -o gen/serverhttp/types.go docs/openapi/swagger.yaml
	oapi-codegen -package serverhttp -generate server -o gen/serverhttp/server.go docs/openapi/swagger.yaml


run:  ## Запустить сервис
	bash -c 'set -a; . ./build/local/.env; set +a; go run cmd/api/main.go'

migr:
	migrate create -ext cql -dir build/migrations/scylladb/migrations $(name)

migrate_up:
	migrate -path build/migrations/scylladb -database "cassandra://localhost:9042/priority_mq?x-multi-statement=true&username=cassandra&password=cassandra" up
	make schema

schema:
	schemagen -pkgname scylladb_schema -cluster localhost:9042 -keyspace priority_mq -output gen/scylladb_schema