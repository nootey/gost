<div align="center">

# Gost

**Keep your files on your own server, and open them in the browser.**

[Quick start](#quick-start) · [Features](#features) · [Docker guide](docs/docker.md) · [Local development](#local-development)

</div>

![Files](docs/dash.png)

## Why Gost

Gost is an alternative to Nextcloud, for those who want to keep their files on their own server with a minimal UI.
No calendar, no office suite, no app store. Just a file host behind a login.

## Features

- **See files without a download.** Open pictures, videos, PDFs and text files in the browser.
- **Uploads that survive a bad connection.** A file goes up in chunks, so any size works, and a broken upload goes on from where it stopped.
- **Whole folders in one go.** Download a folder or many items as one zip.
- **Find it again fast.** Mark favorites, and see your recent files and activity.
- **Mistakes are easy to undo.** Deleted items go to the trash, and you can restore them.
- **Room for others.** Add users, and set a storage limit for each one.

## Quick start

You need Docker and make.

```sh
git clone https://github.com/nootey/gost.git
cd gost
cp .env.example .env    # set SEED_ROOT_PASSWORD and change the default passwords
make docker-up
make docker-seed        # first start only: creates the root user
```

Open http://localhost:5173 and sign in with `SEED_ROOT_USER` and `SEED_ROOT_PASSWORD` from `.env`.

See the [Docker guide](docs/docker.md) for updates, HTTPS and a reverse proxy.

## Local development

The instructions below are for anyone that wants to run the app locally.

### Requirements

- Go 1.27.5+
- Node 22.18+ or 24.11+, and pnpm
- PostgreSQL
- Redis 7+
- Docker, for the optional observability stack (`COMPOSE_PROFILES=observability` in `.env`)

### Getting started

Create the configuration files from their examples and edit them

- `./.env.example` -> `./.env` (set `SEED_ROOT_PASSWORD`)
- `./client/.env.example` -> `./client/.env` (optional, defaults work for local dev)

Run the migrations and seeders, then start the server and the client

```sh
make migrate-up
make seed
make run
cd client && pnpm install && pnpm run dev    # in a second terminal
```

By default, the app will be available at http://localhost:3030.
Log in with the root user from `.env` (`SEED_ROOT_USER` and `SEED_ROOT_PASSWORD`).

## Documentation

- [Docker](docs/docker.md): setup, updates, reverse proxy, users and observability
- [Development](docs/development.md): database, tests, linting and releases

## License

[MIT](LICENSE)
