# ==================================================================================== #
# HELPERS
# ==================================================================================== #

## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

# ==================================================================================== #
# DEVELOPMENT
# ==================================================================================== #

## dev: run the api with live-reload (air)
.PHONY: dev
dev:
	air

## run/api: run the cmd/api application
.PHONY: run/api
run/api:
	go run ./cmd/api

## build: build the cmd/api and cmd/migrate binaries into ./bin
.PHONY: build
build:
	go build -o ./bin/api ./cmd/api
	go build -o ./bin/migrate ./cmd/migrate

# ==================================================================================== #
# DATABASE MIGRATIONS
# ==================================================================================== #

## db/migrations/new name=$1: create a new database migration
.PHONY: db/migrations/new
db/migrations/new:
	@if [ -z "$(name)" ]; then echo "Error: name is required. Usage: make db/migrations/new name=create_users_table"; exit 1; fi
	@echo 'Creating migration files for $(name)...'
	docker run --rm -v $(CURDIR)/migrations:/migrations migrate/migrate create -ext sql -dir /migrations -seq $(name)

## db/migrations/up: apply all up database migrations
.PHONY: db/migrations/up
db/migrations/up:
	@echo 'Running up migrations...'
	go run ./cmd/migrate up

## db/migrations/down: rollback the last database migration
.PHONY: db/migrations/down
db/migrations/down:
	@echo 'Rolling back last migration...'
	go run ./cmd/migrate down 1

# ==================================================================================== #
# QUALITY CONTROL
# ==================================================================================== #

## tidy: tidy module dependencies and format all .go files
.PHONY: tidy
tidy:
	@echo 'Tidying module dependencies...'
	go mod tidy
# 	@echo 'Verifying and vendoring module dependencies...
# 	go mod verify
# 	go mod vendor
	@echo 'Formatting .go files...'
	go fmt ./...

## audit: run quality control checks
.PHONY: audit
audit:
	@echo 'Checking module dependencies...'
	go mod tidy -diff
	go mod verify
	@echo 'Vetting code...'
	go vet ./...
	go tool staticcheck ./...
	@echo 'Running tests...'
	go test -race -vet=off ./...