gen_openapi:
	oapi-codegen -package serverhttp -generate types -o gen/serverhttp/types.go docs/openapi/swagger.yaml
	oapi-codegen -package serverhttp -generate server -o gen/serverhttp/server.go docs/openapi/swagger.yaml


run:  ## Запустить сервис
	bash -c 'set -a; . ./build/local/.env; set +a; go run cmd/api/main.go'