# AGENTS.md

## Cursor Cloud specific instructions

This repo is the `nginx-golang-mysql` Docker Compose sample: a Go backend, an
Nginx reverse proxy, and a MariaDB database. Everything runs in containers, so
Docker is required.

### Services
- `proxy` (Nginx): forwards `/` to the backend. Published on host port `8080`.
- `backend` (Go): serves a JSON list of blog post titles read from MariaDB on `:8000`.
- `db` (MariaDB): database `example`, root password from `db/password.txt`.

### Running the dev stack (non-obvious caveats)
- The Docker daemon is NOT started automatically. Start it once per session,
  e.g. in a background tmux session: `sudo dockerd` (logs to your chosen file).
  Docker commands need `sudo` (the `ubuntu` user is not in the `docker` group).
- Use the development compose file `.docker/docker-compose.yaml` (it builds the
  backend `development` target running `go run` and publishes port `8080`). The
  root `docker-compose.yaml` is the production variant (port `80`, prebuilt binary).
- IMPORTANT: build contexts (`backend`, `proxy`) are relative to the repo root,
  not to `.docker/`. You MUST pass `--project-directory /workspace` or the build
  fails with `path "/workspace/.docker/backend" not found`. Example:
  `sudo docker compose -f .docker/docker-compose.yaml --project-directory /workspace up -d --build`
- The backend waits for the DB on startup, drops/recreates the `blog` table and
  seeds 5 rows, then listens on `:8000`. Give the stack ~20-30s on first boot.
- Verify end-to-end: `curl http://localhost:8080` returns a JSON array of titles.
- The MariaDB image ships the `mariadb` CLI, not `mysql`. To run SQL:
  `sudo docker compose -f .docker/docker-compose.yaml --project-directory /workspace exec -T db sh -c 'mariadb -uroot -p"$(cat /run/secrets/db-password)" example -e "<SQL>"'`

### Lint / build / test (Go backend, host-side)
- From `backend/`: `go build ./...`, `go vet ./...`, `gofmt -l .`.
- There are no automated tests (`*_test.go`) in this repo.
