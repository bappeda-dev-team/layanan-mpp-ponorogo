.PHONY: db migrate seed migrate-down reset run test test-docker dev dev-docker install-hooks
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
install-hooks:
	git config --local core.hooksPath .githooks
test:
	go vet ./...
	go test ./...
	go test -race ./...

# Run the same checks used before building the container binaries.
test-docker:
	docker build --target test --progress=plain .

# Air is version-pinned and downloaded on first use.
dev:
	go run github.com/air-verse/air@v1.63.0 -c .air.toml

dev-docker:
	docker compose -f compose.yaml -f compose.dev.yaml up --build
