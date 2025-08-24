DB_URL = postgresql://admin:admin@localhost:5432/barelytics?sslmode=disable

migrate:
	$(GOPATH)/bin/goose -dir data/migrations postgres $(DB_URL) up 
	$(MAKE) schema
	
migrate-down:
	$(GOPATH)/bin/goose -dir data/migrations  postgres $(DB_URL) down 
	$(MAKE) schema
	
schema:
	mkdir -p ./data/schema && \
	pg_dump $(DB_URL) --schema-only | \
	grep -v -e '^--' -e '^COMMENT ON' -e '^REVOKE' -e '^GRANT' -e '^SET' -e 'ALTER DEFAULT PRIVILEGES' -e 'OWNER TO' | \
	cat -s > ./data/schema/schema.sql