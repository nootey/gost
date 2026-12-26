# Self-hosting with Docker

This guide helps you set up and run Gost with Docker Compose.

## Setup

### Install Docker

- Install Docker Engine by following the official guide
- Start the Docker service on your machine

### Configure your environment

All config lives in one `.env` file next to `docker-compose.yaml`. Copy `.env.example` to `.env` and edit it.
Compose reads it, and the app containers get all of it. Inside Docker, Compose sets only the container hosts, ports and the upload folder.

These are the values to set for a deployment:

| Variable | Default | Description |
|----------|---------|-------------|
| `WEB_CLIENT_DOMAIN` | `localhost` | Your domain. Email links use it. |
| `APP_ENVIRONMENT` | `local` | `production` when users reach the app over HTTPS, for example through a reverse proxy. Production cookies need HTTPS, so log in fails over plain HTTP. Otherwise `development`. |
| `DATABASE_USER` | `postgres` | Database user. |
| `DATABASE_PASSWORD` | `postgres` | Database password. |
| `DATABASE_NAME` | `gost` | Database name. |
| `REDIS_PASSWORD` | empty | Redis password. Required in production. |
| `SEED_ROOT_USER` | `root@local.host` | Email of the first user. |
| `SEED_ROOT_PASSWORD` | empty | Password of the first user. Empty: the seed does not create the user. Production does not accept `password`. |
| `APP_ALLOW_SIGNUP` | `false` | Lets anyone who reaches the app make an account. |
| `MAILER_HOST` | empty | SMTP server for email links. Empty writes the links to the API log. |
| `COMPOSE_PROFILES` | empty | `observability` also starts Prometheus, Loki, Alloy and Grafana. See [Observability](#observability). |
| `GRAFANA_PASSWORD` | `admin` | Grafana admin password. |
| `WEB_CLIENT_PORT` | `5173` | Host port of the app. |
| `GRAFANA_PORT` | `3000` | Host port of Grafana. |
| `WEB_CLIENT_BIND` | `127.0.0.1` | Host address of the app port. `127.0.0.1` keeps it on this machine. `0.0.0.0` opens it to your network. |
| `GRAFANA_BIND` | `127.0.0.1` | Host address of the Grafana port, like `WEB_CLIENT_BIND`. |
| `PROXY_NETWORK` | `gost-proxy` | Network the client and Grafana join. See [Run behind a reverse proxy](#run-behind-a-reverse-proxy). |
| `PROXY_EXTERNAL` | `false` | `true` when `PROXY_NETWORK` is the existing network of your reverse proxy. |

> ⚠️ **Warning:** The defaults are not safe. Set your own passwords before you deploy publicly.

### Images

`docker-compose.yaml` pulls the published images, `nootey/gost` and `nootey/gost-client`.
Each release builds them for amd64 and arm64, so the same file runs on a server and on an ARM board.
`docker-compose.build.yaml` builds them from source instead.

The `up`, `migrate` and `seed` make commands pull the latest published images, so `make docker-up` also updates the app.
The observability images use fixed versions, so a pull does not update them.
To update one, change its tag in `docker-compose.yaml`.
To build from source instead, add `build=1`, for example `make docker-up build=1`.

## Migrations

The `migrate` service runs `migrate up` before the API starts.
Each start applies new migrations, so the first start also creates the schema.

## File owner

The API runs as a user with the fixed id `1000`, not as root. That user must own the `uploads` volume and the `logs/` folder.
On each start, the `permissions` service gives it the files there that belong to another user, and then stops. A new setup needs no extra step.

### Upgrade from a version that ran as root

The files of an older version belong to root. Update `docker-compose.yaml` together with the images, because an older file has no `permissions` service.

1. If `.env` has `APP_ENVIRONMENT=production` and `SEED_ROOT_PASSWORD=password`, change or empty `SEED_ROOT_PASSWORD`. The app does not start with that value. This does not change the password of a root user that already exists, so change that one in the app.
2. Get the new `docker-compose.yaml`.
3. Stop the old API, so it writes no more files as root, then start the new version:

```sh
docker compose stop api
make docker-up
```

Without the source code, use `docker compose pull` and `docker compose up -d` in place of `make docker-up`.
With many files, the first start takes longer.

If the API log says `permission denied`, the files still belong to root. Change the owner by hand and start the API again:

```sh
docker compose run --rm --no-deps --user root --entrypoint chown api -R 1000:1000 /app/logs /app/data/uploads
docker compose up -d
```

## Run the stack

`docker-compose.yaml` holds the app and the observability stack (Prometheus, Loki, Alloy and Grafana).
The observability stack is off by default. To start the services, use:

```sh
make docker-up
```

For the first time setup, set `SEED_ROOT_PASSWORD` in `.env`, then seed the root user after the first start.
The seed makes the user from `SEED_ROOT_USER` and `SEED_ROOT_PASSWORD`, and skips a user that already exists.

```sh
make docker-seed
```

Gost is then available at `http://localhost:<WEB_CLIENT_PORT>`. With observability on, Grafana is at `http://localhost:<GRAFANA_PORT>`.
Both ports listen on `127.0.0.1` only. To reach them from other devices, set `WEB_CLIENT_BIND` and `GRAFANA_BIND` to `0.0.0.0`.
The traffic is then plain HTTP, so keep `APP_ENVIRONMENT=development`.

To restart or stop all services, use:

```sh
make docker-restart
make docker-down
```

## Observability

To turn on Prometheus, Loki, Alloy and Grafana, set this in `.env` and start the stack again:

```sh
COMPOSE_PROFILES=observability
```

To turn them off, empty the value. Compose does not stop services that already run, so stop them once:

```sh
make observability-down
```

Their data stays in the volumes.

## Run behind a reverse proxy

For a host that already runs a reverse proxy, such as Caddy, on a Docker network. The proxy serves HTTPS.

Set these values in `.env`. The network must already exist.

```sh
PROXY_NETWORK=<network of your proxy>
PROXY_EXTERNAL=true
APP_ENVIRONMENT=production
```

The client and Grafana join that network, and the proxy reaches them by container name:

- the app: `gost-client-1:80`
- Grafana: `gost-grafana-1:3000`

The database, Redis and the API stay on the stack's private network. The host ports stay on `127.0.0.1`, so other devices come in only through the proxy.
Start the stack with `make docker-up`, as above.

## Deploy without the source code

A host that only runs the published images needs these files from the repository, in one folder:

- `docker-compose.yaml`
- `.env`
- `config/docker/` (Loki, Alloy, Grafana and the Prometheus rules), only with observability on
- an empty `logs/` folder

When you update from a version that ran as root, follow [these steps](#upgrade-from-a-version-that-ran-as-root).

Start or update the stack from that folder:

```sh
docker compose pull
docker compose up -d
```

The `name:` line in `docker-compose.yaml` sets the project name, and the project name prefixes the volumes. A new name starts with empty volumes, also for the uploaded files.

## Local development

`make run` runs the API on your host. With `COMPOSE_PROFILES=observability` in `.env`, it first starts the observability services from `docker-compose.yaml`.
Prometheus then scrapes the API at `host.docker.internal:<SERVER_PORT>`, not at the `api` container.

To start or stop only the observability services, whatever `.env` says, use:

```sh
make observability-up
make observability-down
```

## Users

Sign up is off by default, so only the root user can log in.
To add another user, set `APP_ALLOW_SIGNUP=true`, start the app again, and make the account on the sign up page.
Then set it back to `false` and start the app again.

The new account must confirm its email before it can log in.
Set the `MAILER_*` values to send the email. With no mailer, the API writes the link to its log: `docker compose logs api`.

## Configuration

### File uploads

Uploads are stored on local disk. Docker keeps them in the `uploads` named volume.
The database keeps the owner, name, size and type of each file.

Files go up in 32 MB chunks over the [tus](https://tus.io) protocol at `/api/uploads/`, so a file of any size works, and a broken upload goes on from where it stopped.
Uploads in progress wait in `UPLOAD_DIR/.partial/`. A job removes the ones that get no new bytes for 24 hours.

| Variable | Default | Description |
|----------|---------|-------------|
| `UPLOAD_DIR` | `./storage/uploads` | Folder for uploaded files. In Docker, Compose sets it to the `uploads` named volume. |
| `UPLOAD_TIMEOUT_SECONDS` | `300` | Time limit for one upload request, which carries one chunk. |

### File downloads

One file downloads as it is. A folder or many items download as one zip.
A background job builds the zip, and the app keeps it for 24 hours.
A zip over `DOWNLOAD_MAX_ZIP_MB`, or one the disk has no room for, streams straight to the browser instead.
A streamed zip uses no disk space, but the browser shows no total size, and the download cannot resume.

| Variable | Default | Description |
|----------|---------|-------------|
| `DOWNLOAD_TIMEOUT_SECONDS` | `3600` | Time limit for one download request. A streamed zip has no time limit. |
| `DOWNLOAD_MAX_ZIP_MB` | `25600` | Largest zip the app builds. |
| `DOWNLOAD_ZIP_CHECK_SECONDS` | `1` | How often a zip job checks that its download still exists. |
| `DOWNLOAD_ZIP_DISK_RESERVE_MB` | `1024` | Disk space a zip build leaves free for uploads and the database. |
