# API

### Migrations

The project uses [goose](https://github.com/pressly/goose) for migrations

```bash
# 1. Install goose
go install github.com/pressly/goose/v3/cmd/goose@latest

# 2. Create a new migration
goose create add_some_column sql

# 3. Apply migrations
make migrate
```

Running `make migrate` will write the current schema into the `/data/schema/schema.sql` file.

Migrations are also automatically applied when the server starts.

To undo the last migration, run:

```bash
make migrate-down
```

### Object Storage

We use MinIO for storing sessions in object storage. To run a local instance, 

1. Run MinIO
```bash
# 1. Start MinIO
docker compose up -d minio

# 2. Initialize the bucket
make init-minio
```

### Switching Environments

For switching between different environments, you need to:

1. update the .env file in this project
2. update the Makefile DB_URl variable to run migrations
3. update the .env in the web-app project

If you get the "invalid token" error, there's a mismatch between the backend and frontend keycloak env. 
Make sure they are both pointing to the same environment.

