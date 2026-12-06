![Document](.github/screenshots.png)

# Document

A small internal app for writing down **why** decisions were made, and keeping that reasoning around.

Each decision is a Markdown document with tags. Every save adds a revision, so the full history stays readable. Anyone can discuss a document in threaded comments. There's no sign-up: an admin creates every account. Nothing is ever hard-deleted. Admins can hide a document or a comment, and replies to a hidden comment stay in place.

Built with [Laravel for Go](https://laravel.com/go), Inertia, React and Postgres.

## Run it

You need Docker. Put [`compose.yaml`](compose.yaml) on the server, and next to it a `.env` file:

```ini
# Generate with: docker run --rm ghcr.io/toyonix/document ./app key:generate --show
APP_KEY=
APP_URL=https://document.example.com
ADMIN_EMAIL=you@example.com
ADMIN_PASSWORD=change-me
DB_PASSWORD=change-me-too
```

```sh
docker compose up -d
```

The app listens on port 8000 (`PORT` changes it). It runs the migrations and creates the admin account on start. Log in with `ADMIN_EMAIL` and add everyone else from **Users**.

`ghcr.io/toyonix/document:latest` is always the `main` branch.

## Develop

The [Nix flake](flake.nix) provides Go, Node and the Laravel CLI.

```sh
nix develop
docker compose up -d postgres
cp .env.example .env    # then set ADMIN_EMAIL and ADMIN_PASSWORD
laravel key:generate
laravel migrate && laravel db:seed
npm ci && npm run dev   # http://localhost:8000
```

Run the tests with `go test ./...`.

## License

[MIT](LICENSE)
