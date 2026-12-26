BEGIN;
CREATE TABLE wp_posts (
    id BIGINT PRIMARY KEY CHECK (id > 0),
    post_title TEXT NOT NULL,
    post_excerpt TEXT NOT NULL,
    post_content TEXT NOT NULL,
    post_status TEXT NOT NULL DEFAULT 'draft',
    post_type TEXT NOT NULL DEFAULT 'post'
);
INSERT INTO wp_posts (id, post_title, post_excerpt, post_content, post_status) VALUES
(1, 'Across the language boundary',
 'A request starts in a Go route and ends in a WordPress template.',
 'Next.js dispatches the request to a Go handler in local development. The handler selects published posts from SQL and starts a fresh PHP request through go-php.

The PHP interpreter began as C source. Wasmify built it into WebAssembly, then wasm2go translated it into Go. The resulting server runs this page without a separate PHP process.', 'publish'),
(2, 'A filesystem in a single file',
 'How WordPress finds its includes inside a Go binary.',
 'WordPress loads hundreds of PHP files during startup. The build packs these files into a compressed archive that Go embeds in the server.

When WordPress asks for an include, a PHP stream wrapper reads the matching source from the archive. The files stay in memory and disappear with the request.', 'publish'),
(3, 'The smallest possible newsroom',
 'One SQL query brings published posts into WordPress.',
 'These posts live in a table called wp_posts. The demo starts with SQLite and can read the same schema from a shared PostgreSQL database.

Go sends the query results to PHP as JSON. WordPress turns each row into a WP_Post and formats the body with its content filters.', 'publish');
COMMIT;
