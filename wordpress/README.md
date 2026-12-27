# WordPress on go-php

Run WordPress 6.9.1 in a Next.js Go Route Handler or a standalone Go server.
The official installer, login form, dashboard, block editor, REST API and
Twenty Twenty-Five theme all run through [go-php](https://github.com/syumai/go-php).
No local PHP installation is required.

## Run locally

Use Go 1.26 or newer, Node.js 22 or newer, and a dedicated empty MySQL or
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
- The checked-in `site/wp.zip` contains the complete upstream directory tree.
  Go embeds it, prepares the PHP filesystem once and serves assets from the same tree.
  Each dynamic request runs its own PHP interpreter.
- [wp-config.php](site/wordpress/wp-config.php) supplies site settings and salts.
  The standard [database drop-in](site/wordpress/wp-content/db.php) extends
  `wpdb`. It passes SQL to [Go](site/bridge.go) on one pooled connection per
  request. Database credentials stay in Go. This sample does not require mysqli.

Rebuild from the pinned, SHA-256-verified release with `sh scripts/bundle.sh`.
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
Use the same secret across instances. Choose a function region near the DB.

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
npx vercel@69.10.0 deploy --temporary --yes --env WP_MYSQL_DSN --env WP_SECRET --env WP_URL
```

If the CLI reports ENOENT for a generated Go bootstrap, run
`node scripts/materialize.mjs` and retry the failed command with `--prebuilt`.
Update the WordPress database options `home` and `siteurl` to the final
origin. Use a fresh test site since links embedded in existing content may
still reference the original origin.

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
