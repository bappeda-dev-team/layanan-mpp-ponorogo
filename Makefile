.PHONY: db migrate seed migrate-down reset run test
export DB_RESET_CONFIRM = $(CONFIRM)
db:
	go run ./cmd/db check
migrate:
	go run ./cmd/db migrate
seed:
	go run ./cmd/db seed
migrate-down:
	go run ./cmd/db down
reset:
	go run ./cmd/db reset
run:
	go run .
test:
	go vet ./...
	go test ./...
	go test -race ./...
