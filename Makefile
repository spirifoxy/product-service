SQLC_VERSION=v1.28
DEEPMAP_VERSION=v2.4
GOLANGCI_LINT_VERSION=v1.63.4

# Install atlas, sqlc and oapi-codegen
.PHONY: install-tools
install-tools:
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@${DEEPMAP_VERSION}
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@${SQLC_VERSION}
	curl -sSf https://atlasgo.sh | sh
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(go env GOPATH)/bin ${GOLANGCI_LINT_VERSION}

# Generate SQLC code
.PHONY: sqlc
sqlc:
	sqlc generate

# Compose up, build images
.PHONY: upb
upb:
	docker-compose up --build

# Compose down, remove volumes
.PHONY: downv
downv:
	docker-compose down -v

# Run linters
.PHONY: lint
lint:
	golangci-lint run

# Run unit tests
.PHONY: test-unit
test-unit:
	go test -short ./...

# Run integration tests
.PHONY: test-integration
test-integration:
	go test ./integration/... -v

# Run all tests
.PHONY: test
test:
	go test ./...

# Create a new migration
.PHONY: migrate-create
migrate-create:
	atlas migrate diff $(name) \
		--dir "file://sql/migrations" \
		--to "file://sql/schema/schema.sql" \
		--dev-url "docker://postgres/17"

# Generate server and models for v1  
generate-v1:
	rm -f api/v1/_gen/server.gen.go
	oapi-codegen --config=api/v1/_config/server.yaml -o=api/v1/_gen/server.gen.go api/v1/openapi.yaml
	rm -f api/v1/_gen/models.gen.go
	oapi-codegen --config=api/v1/_config/models.yaml -o=api/v1/_gen/models.gen.go api/v1/openapi.yaml
