SQLC_VERSION=v1.28
DEEPMAP_VERSION=v2.4

# Install atlas, sqlc and oapi-codegen
.PHONY: install-tools
install-tools:
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@${DEEPMAP_VERSION}
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@${SQLC_VERSION}
	curl -sSf https://atlasgo.sh | sh

# Compose up
.PHONY: up
up:
	docker-compose up

# Compose down, remove volumes
.PHONY: downv
downv:
	docker-compose down -v

# Create a new migration
.PHONY: migrate-create
migrate-create:
	atlas migrate diff $(name) \
		--dir "file://migrations" \
		--to "file://schema/schema.sql" \
		--dev-url "docker://postgres/17"

# Generate server and models for v1  
generate-v1:
	rm -f api/v1/_gen/server.gen.go
	oapi-codegen --config=api/v1/_config/server.yaml -o=api/v1/_gen/server.gen.go api/v1/openapi.yaml
	rm -f api/v1/_gen/models.gen.go
	oapi-codegen --config=api/v1/_config/models.yaml -o=api/v1/_gen/models.gen.go api/v1/openapi.yaml
