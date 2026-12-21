.PHONY: run generate generate-proto migrate migrate-down test test-integration

-include .env
export

run:
	go run ./cmd/trip-service

generate: generate-proto
	go tool oapi-codegen -generate types,chi-server -package api -o internal/gen ...

generate-proto:
	go get -tool google.golang.org/protobuf/cmd/protoc-gen-go
	go get -tool google.golang.org/grpc/cmd/protoc-gen-go-grpc
	protoc \
		--go_out=internal/generated --go_opt=paths=source_relative \
		--go-grpc_out=internal/generated --go-grpc_opt=paths=source_relative \
		-I contracts/proto \
		contracts/proto/trip/v1/trip_service.proto \
		contracts/proto/push/v1/push.proto

migrate:
	go tool goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	go tool goose -dir migrations postgres "$(DATABASE_URL)" down

test:
	go test -race ./...

test-integration:
	DATABASE_URL="$(DATABASE_URL)" go test -tags=integration ./internal/reposito...