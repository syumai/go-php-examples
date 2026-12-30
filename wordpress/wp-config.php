<?php
// The SQLite drop-in handles the database locally.
define('DB_NAME', 'wordpress');
define('DB_USER', '');
define('DB_PASSWORD', '');
define('DB_HOST', 'localhost');
define('DB_CHARSET', 'utf8mb4');
define('DB_COLLATE', '');
define('WP_HOME', getenv('WP_URL'));
define('WP_SITEURL', WP_HOME);
define('DISABLE_WP_CRON', true);
define('DISALLOW_FILE_MODS', true);
define('WP_HTTP_BLOCK_EXTERNAL', true);
define('WP_DEBUG', false);
define('WP_DEBUG_DISPLAY', false);
foreach (['AUTH', 'SECURE_AUTH', 'LOGGED_IN', 'NONCE'] as $type) {
    foreach (['KEY', 'SALT'] as $suffix) {
        $name = $type . '_' . $suffix;
        define($name, hash_hmac('sha256', $name, getenv('WP_SECRET')));
    }
}
$table_prefix = 'wp_';
if (!defined('ABSPATH')) {
    define('ABSPATH', __DIR__ . '/');
}
// This runtime has no outbound mail transport.
$GLOBALS['wp_filter']['pre_wp_mail'][10][] = [
    'function' => static fn() => false,
    'accepted_args' => 0,
];
require_once ABSPATH . 'wp-settings.php';
