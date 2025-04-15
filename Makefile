run:
	@echo "Running the application..."; \
	trap 'exit 0' INT; \
	go run .

sqlc:
	sqlc generate
migrate-up:
	migrate -path db/migration -database "postgresql://postgres:secret@localhost:5432/tracing?sslmode=disable" -verbose up