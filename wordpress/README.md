# WordPress on a Next.js Go Route Handler

Use `wordpress/` as the project root for Next.js and Vercel.

Field Notes runs WordPress 6.9.1 inside a Go process using
[go-php](https://github.com/syumai/go-php). Publish a plain-text article from
a WordPress admin screen and read it on the journal homepage. SQLite and
PostgreSQL use the same six-column subset of the WordPress posts table.

## Run locally

Use Node.js 22 or later, npm and Go with automatic toolchain downloads enabled.
The module selects Go 1.27.5. The first build compiles the generated PHP runtime.

```sh
npm ci
npm test
npm run build
npm start -- -H 127.0.0.1
```

The default database is private to each process and starts with three posts.
The editor is disabled until you configure a password. To enable publishing
and keep posts across restarts, run these commands once in a fresh checkout
with the SQLite CLI and OpenSSL installed.

```sh
sqlite3 journal.sqlite < site/seed.sql
(umask 077; set -C; printf 'WP_ADMIN_PASSWORD=%s\nWP_SQLITE_PATH=%s/journal.sqlite\n' \
  "$(openssl rand -hex 24)" "$PWD" > .env.local)
```

Restart the server. Open [Add Post](http://127.0.0.1:3000/wp-admin) and sign in
with the username `admin` and the value of `WP_ADMIN_PASSWORD` in `.env.local`.
Enter a title and body and click **Publish**. The browser redirects to the
new article. Open [the index](http://127.0.0.1:3000/) to see it listed first.

Use a long random password of at least 16 bytes. Keep the app on loopback for
local development and use HTTPS on any public deployment. The Go handler
uses HTTP Basic authentication and checks an expiring form token before
starting a write transaction. Credentials stay in Go.

## How a request works

1. Next.js uses the experimental Go routes feature in the pinned canary.
   [app/route.go](app/route.go) handles the public index and detail pages.
   [app/wp-admin/route.go](app/wp-admin/route.go) handles editor GET and POST.
2. [site/site.go](site/site.go) creates a request-local PHP runtime with a
   15-second deadline. At most two requests run in PHP per server process.
3. [site/bridge.go](site/bridge.go) prepares a shared, read-only PHP
   filesystem from the embedded archive once per process. PHP reads code
   and admin styles directly. Only the database callback crosses the Go
   binding through `wp_go_query`.
4. [site/bootstrap.php](site/bootstrap.php) loads wp-settings.php. The
   database drop-in calls journal_load_database, which installs the
   [wpdb adapter](site/db.php) for the supported statements.
5. [site/admin.php](site/admin.php) registers an admin page with
   `add_menu_page`, loads the WordPress admin header and footer and renders
   `wp_editor` in plain-text mode. Publishing calls `wp_insert_post`, which
   calls the drop-in's insert method. Go commits only when the returned post
   ID matches the database result. The public template renders WP_Post
   objects and applies the_content filters.

## Scope

This demo supports listing the latest 50 published posts, reading one by
numeric ID and creating a new post. It has a single editor identity. The
WordPress login system, block editor, media, categories, revisions, updates,
deletes and general plugin support are outside its scope. Only three
parameterized SQL templates are accepted. Other WordPress core queries
return empty results and a filter supplies the site options. Use a dedicated
demo database and trusted PHP code. Concurrent inserts can conflict and
return 503, in which case retry the submission.

## Shared PostgreSQL

Use a dedicated empty database. Run the seed once with a setup account and
give the runtime account SELECT and INSERT on wp_posts. Use the provider's
TLS settings and a pooled endpoint for serverless deployments.

```sh
psql "$SETUP_POSTGRES_URL" -v ON_ERROR_STOP=1 -f site/seed.sql
# Set WP_POSTGRES_URL and WP_ADMIN_PASSWORD in your server environment.
npm start
```

`WP_POSTGRES_URL` takes precedence over `WP_SQLITE_PATH`. Each process opens
at most two PostgreSQL connections. The app never seeds an external database.
The setup credential should stay out of the deployment.

## Deploy to Vercel

Set `WP_POSTGRES_URL` and `WP_ADMIN_PASSWORD` as server-side environment
variables and redeploy. Without PostgreSQL, the demo uses in-memory SQLite.
A published post can disappear when another instance handles the next request
or the process restarts. A local SQLite file is for local development only.

The tested CLI (69.10.0) omitted Next.js native Go routes from its function
output. [vercel.json](vercel.json) rewrites both routes to a Vercel Go
Function. [api/index.go](api/index.go) calls the same GET and POST functions
directly, bypassing the Next.js native dispatcher on Vercel.

With a signed-in CLI, run `npx vercel@69.10.0 deploy --prod`. For a temporary
preview, export a fresh `WP_ADMIN_PASSWORD` in your shell and run
`npx vercel@69.10.0 deploy --temporary --yes --env WP_ADMIN_PASSWORD`.
If the CLI reports ENOENT for the temporary bootstrap executable, retry with
the materialized build output.

```sh
node scripts/materialize.mjs
npx vercel@69.10.0 deploy --temporary --yes --env WP_ADMIN_PASSWORD --prebuilt
```

## Verification

Run `sh scripts/check.sh http://127.0.0.1:3000` against a seeded server.
`npm test` exercises SQLite, authentication, form tokens, publishing and
public rendering. For PostgreSQL, set `WP_TEST_POSTGRES_URL` to a dedicated
test database with permission to create temporary tables and run `npm test`.

## Rebuild the WordPress bundle

Run `sh scripts/bundle.sh` from this directory. It verifies the SHA-256
digest of the [WordPress source](https://wordpress.org/wordpress-6.9.1.tar.gz).
The [generator](cmd/bundle/main.go) packs unmodified PHP sources and selected
admin styles into site/wp.zip along with the wp-content/db.php loader.
The extracted files stay outside the interpreter's 16 MiB source limit.

## WordPress handler performance

Run the serial benchmark with Go 1.27.5. No live database or external
credentials are used. Each run opens a seeded in-memory SQLite store,
warms the handler once, checks every response and verifies committed
posts outside the timed loop.

```sh
go test ./site -run '^$' -bench BenchmarkSite -benchtime=3x -count=5
```

Medians from five runs on an Apple M2 Pro, macOS arm64, WordPress 6.9.1,
PHP 8.6.1. Timings include httptest request creation and handler execution.
Network, Next.js routing and Vercel cold starts are excluded.

| Handler | Stream wrapper | Shared filesystem | Go allocation volume before → after |
| --- | ---: | ---: | ---: |
| Index | 185.90 ms | 132.61 ms | 45.41 → 1.16 MB |
| Article | 184.79 ms | 136.15 ms | 45.51 → 1.17 MB |
| Missing post | 183.91 ms | 129.48 ms | 45.40 → 1.15 MB |
| Editor | 210.82 ms | 146.05 ms | 50.93 → 1.91 MB |
| Publish | 200.96 ms | 138.25 ms | 48.98 → 1.16 MB |

Raw results are in [before](benchmarks/before.txt) and [after](benchmarks/after.txt).
Both versions load the archive during warm-up. The baseline uses go-php
922b495 and the old JSON file callback. Go allocation volume measures bytes
allocated per operation, excluding retained archive storage.
See [the public WordPress suite](https://github.com/syumai/go-php/blob/main/bench/WORDPRESS.md)
for native PHP comparisons and filesystem setup costs.

Distributed under GPL-2.0-or-later. See [WordPress licensing and credits](WORDPRESS-LICENSE.txt).
