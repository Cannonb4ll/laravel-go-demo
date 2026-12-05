# laravel-go-demo

A small [Laravel for Go](https://laravel.com/go/docs) application for testing Go sites on [Ploi](https://ploi.io). It is the official [laravel/go](https://github.com/laravel/go) starter (Inertia, React, Tailwind), switched to SQLite, with one page that shows whether each part of a deploy works:

- **Visits**: every full page load increments a counter stored in SQLite. This shows the web server and the database work.
- **Last scheduler heartbeat**: the `demo:heartbeat` command runs every minute from the scheduler and records the time. This shows cron and `schedule:run` work.
- **Jobs processed**: the "Dispatch a job" button pushes a job onto the database queue. A queue worker increments the counter when it runs it. This shows `queue:work` works.

The health route is `/up`.

## Deploying on Ploi

1. Create a site with project type **Go**.
2. Install this repository.
3. Deploy. Ploi runs `npm ci`, `npm run build` and `go build -o app .`, runs `./app migrate --force`, and restarts the binary.
4. On the site's **Go** tab, enable the scheduler and the queue worker.

The visit counter goes up when you load the page. Within a minute the heartbeat shows up. Jobs you dispatch are processed a few seconds later; the page refreshes its numbers every 5 seconds.

Things to know when running it on a server:

- The SQLite database is `storage/app/database.sqlite`. The app creates the file the first time it connects, so `migrate` creates it, as long as `storage/app` exists (it is part of this repository).
- Start the binary from the project directory. It reads `.env`, `public/` and `storage/` relative to its working directory. Migrations and views are compiled into the binary (with `APP_DEBUG=true` it reads `resources/views/` from disk when that directory exists).
- It listens on `127.0.0.1:8000` unless `SERVER_HOST` and `SERVER_PORT` say otherwise.
- With `APP_ENV=production`, requests for a host other than the one in `APP_URL` (or its subdomains) get a `400`, so set `APP_URL` to the site's domain. Only `/up` answers for any host.
- `APP_KEY` is `base64:` followed by 32 random bytes in standard, padded base64. `./app key:generate --show` prints a new one.
- The app trusts `X-Forwarded-*` headers from `127.0.0.1` only, which is where nginx connects from.

## Running locally

You need Go 1.27 or newer and Node 22.18+ or 24.11+.

```shell
go run . key:generate   # creates .env from .env.example and sets APP_KEY
go run . migrate
npm ci
npm run dev             # web server, queue worker and Vite
```

Run the scheduler in another terminal with `go run . schedule:work`, and the tests with `go test ./...`. The tests use an in-memory SQLite database, so they don't touch `storage/app/database.sqlite`.

## License

MIT, like the starter it is based on. See [LICENSE.md](LICENSE.md).
