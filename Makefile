run:
	@echo "Running the application..."; \
	trap 'exit 0' INT; \
	go run .

sqlc:
	sqlc generate