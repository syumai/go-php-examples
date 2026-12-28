# WordPress on go-php

Run WordPress 6.9.1 in a Next.js Go Route Handler or a standalone Go server.
The official installer, login form, dashboard, block editor, REST API and
Twenty Twenty-Five theme all run through [go-php](https://github.com/syumai/go-php).
No local PHP installation is required.

## Run locally without a database service

Use Go 1.27.5+, Make, a POSIX shell, curl, tar and shasum. The setup step downloads
the pinned WordPress and SQLite plugin releases and verifies their SHA-256
digests on first use. Go Modules fetches go-php. No local MySQL server,
npm installation, PHP CLI or database credentials are required.

```sh
make test
make run
```

Open http://127.0.0.1:8080/wp-admin/install.php and create a local
administrator account. Log in at http://127.0.0.1:8080/wp-admin/ and
publish a post. The database and generated secret persist under `.local/`.
Keep this directory private. Stop the server and move it aside to start
fresh. Use `make run PORT=8081` to change the port. Use the same port
when returning to a site. This loopback example serializes PHP requests.

The standalone path uses [SQLite Database Integration 2.1.16](https://downloads.wordpress.org/plugin/sqlite-database-integration.2.1.16.zip)
(GPL-2.0-or-later, license included in cmd/local/sqlite-plugin.zip).
The plugin uses the built-in SQLite3 extension for its version checks
and PDO SQLite for queries. Its PHP sources are installed unchanged. The upstream archive
has SHA-256 `ccc69cada05983e6c2dac8c0962b548c437b4c96c00ea41b0e130fc128671391`.

## Optional Next.js and MySQL configuration

Use Go 1.27.5 or newer, Node.js 22 or newer, and a dedicated empty MySQL or
MariaDB database. Give the database user permission to create and modify
tables in that database. Set the following in your shell, replacing the
example credentials. Keep the secret stable across restarts.

```sh
export WP_MYSQL_DSN='wp:password@tcp(127.0.0.1:3306)/wordpress'
export WP_SECRET="$(openssl rand -hex 32)"
export WP_URL=http://127.0.0.1:3000
export WP_ALLOW_INSTALL=1
npm ci
npm run build
npm start -- --hostname 127.0.0.1
```

1. Open [the installer](http://127.0.0.1:3000/wp-admin/install.php). Choose a site name, administrator account and strong password.
2. Stop the server, run `unset WP_ALLOW_INSTALL`, then start it again. The installer is available only with explicit opt-in and a loopback site URL. Keep the listener on loopback during installation.
3. Sign in at [/wp-admin/](http://127.0.0.1:3000/wp-admin/). Choose **Posts → Add Post**, enter a title and text, then click **Publish** and confirm. Open the home page in a private window to see the published post.

For the standalone server, use the same environment and run the following
in place of the npm commands.

```sh
sh scripts/prepare.sh
WP_LISTEN=127.0.0.1:3000 go run ./cmd/server
```

Use an origin without a trailing slash for `WP_URL`. Remote origins require
HTTPS. Use a TLS-enabled DSN for a remote database. The previous demo used
a custom SQLite or PostgreSQL schema. This version uses WordPress tables
with the `wp_` prefix and does not migrate that data.

## How it works

- [app/route.go](app/route.go) delegates requests to [site](site/site.go).
  Next.js rewrites nested paths to the root handler. [api/index.go](api/index.go)
  provides a Vercel Go entry point with rewrites in [vercel.json](vercel.json).
- The generated `site/wp.zip` contains the complete upstream directory tree.
  Go embeds it, prepares the PHP filesystem once and serves assets from the same tree.
  Each dynamic request runs its own PHP interpreter.
- [wp-config.php](site/wordpress/wp-config.php) supplies site settings and salts.
  The standard [database drop-in](site/wordpress/wp-content/db.php) extends
  `wpdb`. It passes SQL to [Go](site/bridge.go) on one pooled connection per
  request. Database credentials stay in Go. This sample does not require mysqli.

The npm build and dev scripts prepare the archive automatically. Before direct Go commands, run `sh scripts/prepare.sh`. Rebuild from the pinned, SHA-256-verified release with `sh scripts/bundle.sh`.
To include a custom theme, copy it into `wp-content/themes/` in a clean
unpacked distribution and run the following from this project.

```sh
go run ./cmd/bundle /path/to/wordpress
npm run build
```

The bundle includes every file from the input tree. Keep credentials, site
backups and local configuration out of it. The two files supplied by this
project must be absent from the input.

## Deploy to Vercel

This directory is the project root for both the Next.js example and the
Vercel Go function. Select `wordpress` as the root for a Git integration,
or run the CLI here. Use an isolated, network-accessible MySQL-compatible
database with TLS. Run the installer from the loopback server above against
that database. Stop the server and unset `WP_ALLOW_INSTALL`.

Set `WP_MYSQL_DSN`, `WP_SECRET` and `WP_URL` in the Vercel project before
deploying. Use the public HTTPS origin for `WP_URL`. Without an explicit
origin the example uses `VERCEL_URL`, which can require Vercel authentication.
Use the same secret across instances. Choose a function region near the DB. For this sample, set
`WP_PAGE_CACHE=1` to enable the public page cache described below.

```sh
npx vercel@69.10.0 deploy --prod
```

For an anonymous test deployment, export the database DSN and secret
locally and run the following. Once the temporary URL is assigned, export
it as `WP_URL` and redeploy from the same directory to use the public alias
for login, cookies and links.

```sh
npx vercel@69.10.0 deploy --temporary --yes --env WP_MYSQL_DSN --env WP_SECRET
# Set WP_URL to the assigned HTTPS origin, without a trailing slash.
npx vercel@69.10.0 deploy --temporary --yes --env WP_MYSQL_DSN --env WP_SECRET --env WP_URL --env WP_PAGE_CACHE=1
```

If the CLI reports ENOENT for a generated Go bootstrap, run
`node scripts/materialize.mjs` and retry the failed command with `--prebuilt`.
Update the WordPress database options `home` and `siteurl` to the final
origin. Use a fresh test site since links embedded in existing content may
still reference the original origin.

## Performance on Vercel

Static files use a one-day browser and CDN cache. WordPress combines
registered admin styles and scripts using its own loaders. Those two
endpoints run without a database connection. Rebuild the bundle when
changing assets and change their versioned URLs to avoid stale browser copies.

Set `WP_PAGE_CACHE=1` on every instance of this single-site example to
reuse anonymous GET responses. Leave it unset for sites with personalized
themes or plugins. Installation always disables the page cache.

- Only the home page, plain numeric post links and the default REST posts
  list qualify. Cookies, authorization, nonces, Origin and preview parameters
  bypass the cache. Errors and responses setting cookies are excluded.
- Each warm instance keeps at most 32 entries of up to 512 KiB for 30 seconds.
  Every lookup checks a shared revision in `wp_options`. The Go database
  bridge advances it after a request changes rows. A direct database edit
  or a failed revision update can leave an entry stale until expiry.
- Dynamic responses remain private with `no-store` at the browser and CDN.
  Inspect `Server-Timing` for the application time, database time, SQL count
  and page cache status. A CDN miss can still be an application cache hit.

### Deployment measurements

These observations used the same temporary Vercel URL, a Tokyo client, a
Go function in Portland and a TiDB Cloud Zero database. The test site
contained three published posts. The baseline was the sample before page
caching, asset caching and admin script concatenation.

| Chromium navigation | Before | After |
| --- | ---: | ---: |
| Home, second visit | 1,468 ms | 402 ms |
| Article, second visit | 1,614 ms | 369 ms |
| Login form, first visit | 931 ms | 1,302 ms |
| Dashboard, second visit | 2,119 ms | 1,654 ms |
| Block editor, first visit after dashboard | 3,660 ms | 2,181 ms |

These are individual navigation load times, not editor readiness times.
Each run used a fresh Chromium context after the HTTP benchmark. Dashboard
resources transferred over the network fell from 99 to zero on the second
visit. Editor resource transfers fell from 137 to 33. Login and admin HTML
always execute PHP. The first login navigation was slower in this run.

| Anonymous request | Median before | Median after |
| --- | ---: | ---: |
| Home | 1,017 ms | 554 ms |
| Article | 1,140 ms | 645 ms |
| REST post list | 870 ms | 188 ms |
| Dashicons CSS | 131 ms | 15 ms |
| Login form | 665 ms | 675 ms |

Run `WP_BENCH_POST=123 node scripts/bench.mjs` with `WP_URL` set and replace
123 with a public post ID. The script measures time to response headers,
discarding one warmup and taking the median of five sequential requests.
It includes network latency and instance changes. A page cache hit took
about 15 ms inside Go, including the revision query. The first home and
article requests after deployment took 1.61 and 1.91 seconds end to end.
Cold starts and database latency still affect uncached requests.

## Scope

This is a single-site example using plain permalinks. The embedded tree is
read-only. Media uploads, runtime theme and plugin installation, automatic
updates, scheduled tasks, outbound HTTP through the WordPress HTTP API and
email delivery are disabled or unsupported. Use trusted PHP code only.
For a hosted test, provision the database locally first, set the final site
URL and a stable secret in the hosting environment and leave installation
disabled. Review the WordPress version and hosting limits before deployment.

## Verification

```sh
npm test
go vet ./...
sh scripts/check.sh "$WP_URL"
WP_TEST_MYSQL_DSN="$WP_MYSQL_DSN" go test ./site -bench=. -benchmem
```

The smoke checks and benchmarks require an installed test site. To exercise
the English block editor on a disposable local site, set `WP_TEST_USER` and
`WP_TEST_PASSWORD` to a user who can publish. The following test creates a
real public post and checks it as a guest via REST, the permalink and the home page.

```sh
npx playwright install chromium
npm run test:publish
```

To run the same publishing test against a disposable HTTPS deployment,
explicitly authorize its origin with `WP_TEST_PUBLISH_ORIGIN="$WP_URL" npm run test:publish`.
Never point the test at a live blog.

WordPress is distributed under the [GNU GPL](WORDPRESS-LICENSE.txt).

### Uncached application benchmark

To isolate PHP and the SQL bridge, run the handler directly against an
installed English test site using the default theme. Set `WP_TEST_MYSQL_DSN`,
`WP_URL`, `WP_SECRET`, `WP_TEST_USER` and `WP_TEST_PASSWORD`. Pick a public
post the test account can edit. Logging in creates a session and opening
the editor can update the edit lock, so use a disposable database.

```sh
WP_BENCH_POST=5 GOMAXPROCS=2 go test ./site -run '^$' -bench '^BenchmarkApp$' -benchtime=3x -count=5
```

The benchmark disables the page cache, logs in before timing, then exercises
the home page, article, REST posts, dashboard and block editor. It checks
the status and content of each response. See the [go-php runtime results](https://github.com/syumai/go-php/blob/e1e935c/bench/WORDPRESS.md#runtime-tuning-with-page-caching-disabled)
for the before and after comparison with local MariaDB.

### Local benchmark snapshot

On an Apple M2 Pro with a local MariaDB socket, five iterations per route
gave the following mean times. These are short in-process measurements with
the PHP filesystem prepared before timing. They exclude Next.js, the
network, browser rendering and serverless cold starts.

| Request | Mean time |
| --- | ---: |
| Home page | 162.7 ms |
| Login form | 135.1 ms |
| REST post list | 149.3 ms |
| Dashicons CSS | 0.38 ms |
