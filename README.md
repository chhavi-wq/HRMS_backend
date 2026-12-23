# hrms_backend
# HRMS_backend

## Run locally with Docker Compose

Generate a local AES key and start the API and PostgreSQL:

```sh
export AES_KEY="$(openssl rand -hex 16)"
docker compose up --build
```

The API listens on `http://localhost:8080`. PostgreSQL data is kept in the
`hrms-postgres-data` volume. The default database password in `compose.yaml` is
for local development only; set `POSTGRES_PASSWORD` before starting Compose if
you need a different one. Do not use the development defaults in production.

The SQL files in `migrations/` are not applied automatically. Apply the required
migrations to the database before using endpoints that need the schema.

Stop the containers with `docker compose down`. Add `-v` only when you intend to
delete the local database volume as well.

## CI

GitHub Actions runs `go test ./...`, `go build ./...`, and builds the Docker
image on each push and pull request.
