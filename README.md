# go-php examples

Runnable applications using [go-php](https://github.com/syumai/go-php).
Start with [Laravel](laravel) for a front controller, or [Shop](shop) for a small CLI.
Run each example from its own directory.

| Example | What it demonstrates |
| --- | --- |
| [Shop](shop) | Relative includes, script arguments, tests and a single executable with gphp |
| [Laravel](laravel) | A Go HTTP server running Laravel routes, Blade, form validation and JSON responses |
| [Next.js + WordPress](wordpress) | Next.js Go Route Handler and Vercel deployment for full WordPress with the standard installer, block editor and MySQL or MariaDB |
| [Compatibility](compatibility) | Upstream PHPUnit tests, library operations and CLI checks compared with native PHP |

The [test report](compatibility/RESULTS.md) compares 5,338 upstream tests,
55 library operations and 11 CLI commands with native PHP.

The framework examples use different PHP extension subsets. See each README for
the supported features and build dependencies. The WordPress example retains
its [license and credits](wordpress/WORDPRESS-LICENSE.txt).
