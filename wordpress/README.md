# WordPress with Go and SQLite

Run WordPress 6.9.1 from a normal, writable `public/` directory. Go serves
static assets and passes the WordPress front controller, login and admin
requests to [go-php](https://github.com/syumai/go-php). SQLite stores the site
locally. This example runs without Node.js, PHP CLI or a database service.

## Run

Copy this directory and use Go 1.27.5+, Make, a POSIX shell, curl, shasum,
tar and unzip. Run the following command from the copy.

```sh
make run
```

1. Open [the installer](http://127.0.0.1:8080/wp-admin/install.php) and create a local administrator.
2. Sign in to [the dashboard](http://127.0.0.1:8080/wp-admin/).
3. Open **Posts → Add Post**, enter a title and text, then click **Publish** and confirm.
4. Visit [the home page](http://127.0.0.1:8080/) to read the post.

Use `make run PORT=8081` to change the port. Keep the same port across
restarts. This development server binds to loopback and serializes PHP
requests. Outbound mail, cron and dashboard file modifications are disabled.

## Files and setup

- [prepare.sh](prepare.sh) downloads and verifies WordPress and the official
  [SQLite Database Integration 2.1.16](https://downloads.wordpress.org/plugin/sqlite-database-integration.2.1.16.zip)
  plugin. It installs the plugin's `db.copy` as `wp-content/db.php` and
  copies [wp-config.php](wp-config.php) into the new site.
- [main.go](main.go) mounts `public/` as the PHP filesystem root. Edit
  themes directly under `public/wp-content/themes/`. The database lives
  under `public/wp-content/database/` and the server secret in `.secret`.
- Subsequent runs reuse the site. Back up both `public/` and `.secret`
  before moving them aside to start fresh. Keep these files private.

## Run individual steps

```sh
make prepare
go run .
# After stopping the server
make test
```

The test installs WordPress, reopens it, checks the home page, REST API and
static files, and verifies that private files stay inaccessible. It downloads
fresh archives and leaves your local site alone.

## Keep an existing SQLite site

If you ran the previous example with `make run`, stop the server and back
up `.local/` first. To migrate into an empty example directory, copy the
old `.local/site/wordpress/` directory to `public/`, including hidden
files, and copy `.local/secret` to `.secret`. Replace the copy of
`public/wp-config.php` with the new [wp-config.php](wp-config.php).
Run `make run` on the original port. The old directory remains untouched.

See the [WordPress license](WORDPRESS-LICENSE.txt) and the GPL-2.0-or-later
plugin license in the downloaded plugin. For a MySQL-backed deployment,
see [Next.js + WordPress](../nextjs-wordpress).
