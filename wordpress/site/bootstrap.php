<?php
ini_set('display_errors', '0');
ini_set('log_errors', '1');
if ($request->admin) define('WP_ADMIN',true);
define('ABSPATH','/');
define('WP_CONTENT_DIR',ABSPATH.'wp-content');
define('WP_HOME','https://example.org');
define('WP_SITEURL',WP_HOME);
define('WP_DEBUG',false);
define('WP_DEBUG_DISPLAY',false);
define('WP_DISABLE_FATAL_ERROR_HANDLER',true);
define('DISABLE_WP_CRON',true);
define('DISALLOW_FILE_MODS',true);
define('WP_HTTP_BLOCK_EXTERNAL',true);
define('WP_CACHE',false);
$table_prefix='wp_';
$_SERVER=['HTTP_HOST'=>'example.org','SERVER_NAME'=>'example.org','HTTPS'=>'on','SERVER_PORT'=>'443','REQUEST_URI'=>'/','SERVER_PROTOCOL'=>'HTTP/1.1','REQUEST_METHOD'=>'GET','PHP_SELF'=>'/index.php','SCRIPT_NAME'=>'/index.php','SCRIPT_FILENAME'=>'/index.php','DOCUMENT_ROOT'=>'/'];

function journal_load_database(){
 global $wpdb;
?>
/*DB*/
add_filter('pre_wp_load_alloptions',function(){
 return ['siteurl'=>WP_HOME,'home'=>WP_HOME,'blogname'=>'Field Notes','blogdescription'=>'A WordPress journal on Go','html_type'=>'text/html','blog_charset'=>'UTF-8','template'=>'demo','stylesheet'=>'demo','active_plugins'=>'a:0:{}','timezone_string'=>'UTC','date_format'=>'F j, Y','gmt_offset'=>'0','posts_per_page'=>'10','permalink_structure'=>'','db_version'=>'60717','WPLANG'=>'','users_can_register'=>'0'];
});
}
require ABSPATH.'wp-settings.php';

if ($request->admin) {
    /*ADMIN*/
    return;
}
$entries = $selected ? [$wpdb->get_row("SELECT * FROM wp_posts WHERE ID = $selected LIMIT 1")] : $wpdb->get_results(JournalDB::LIST_SQL);
if ($selected && !$entries[0]) { echo 'NOT_FOUND'; return; }
$posts = [];
foreach ($entries as $entry) {
    $posts[$entry->ID] = new WP_Post($entry);
}
?>
<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title><?= $selected ? htmlspecialchars($posts[$selected]->post_title, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8', false).' · ' : '' ?><?= htmlspecialchars(get_bloginfo('name')) ?></title>
<style>
*{box-sizing:border-box}body{margin:0 auto;padding:0 6vw;color:#142e38;background:#faf8ef;max-width:1080px;font:17px/1.6 system-ui}
a{color:inherit;text-decoration:none}a:hover{color:#b23e1b}header,footer,aside{display:flex;justify-content:space-between;align-items:center;gap:1em;flex-wrap:wrap;font: bold 12px/1.5 monospace;letter-spacing:.08em;text-transform:uppercase}
header,footer{padding:24px 0;border-bottom:2px solid}footer{border-top:2px solid;border-bottom:none;margin-top:32px}header a{font: bold 26px Georgia;text-transform:none;letter-spacing:-1px}
svg{width:100%;display:block;margin:28px 0}section{display:grid;grid-template-columns:48px 1fr auto;align-items:baseline;border-top:1px solid #b8bfb9;padding:22px 0}b{color:#b23e1b;font:16px monospace}
h1,h2{font:normal clamp(28px,4vw,43px)/1.1 Georgia;margin:0;letter-spacing:-.035em}h1{font-size:clamp(44px,7vw,78px);margin:28px 0}p{margin:.6em 0;color:#405962}aside{margin:26px 0}article{max-width:690px;margin:48px auto 80px}article p{font:22px/1.6 Georgia;margin:1.2em 0}small{font-size:24px}
</style>
<header><a href="/">◒ Field Notes</a>WordPress on Go</header>
<main>
<?php if (!$selected): ?>
<svg viewBox="0 0 920 240" aria-hidden="true">
<rect width="920" height="240" fill="#b9dcd8"/><circle cx="650" cy="100" r="72" fill="#ff6235"/>
<path fill="#649c9a" d="M0 140L165 42 345 154 485 67 690 180 920 64V240H0"/>
<path fill="#fdf7df" d="M110 75L165 42 237 87 182 70 160 83 150 67Z"/>
<path fill="#225864" d="M0 105Q180 110 410 212Q720 90 920 110V240H0"/>
<path fill="#142e38" d="M0 150Q230 130 520 240H0M650 240L920 140V240"/>
</svg>
<aside><h1 style="font:inherit;letter-spacing:inherit;margin:0">Engineering journal</h1><?= count($posts) ?> entries</aside>
<?php foreach ($posts as $post): ?>
<a href="/?p=<?= $post->ID ?>"><section><b><?= sprintf("%02d", $post->ID) ?></b><div><h2><?= htmlspecialchars($post->post_title, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8', false) ?></h2><p><?= htmlspecialchars($post->post_excerpt, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8', false) ?></p></div><small>↗</small></section></a>
<?php endforeach; else: $post = $posts[$selected]; ?>
<article><aside><a href="/">← All entries</a>Note <?= sprintf("%02d", $selected) ?></aside>
<h1><?= htmlspecialchars($post->post_title, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8', false) ?></h1>
<?= apply_filters('the_content', htmlspecialchars($post->post_content, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8', false)) ?>
</article>
<?php endif ?>
</main>
<footer>WordPress <?= $wp_version ?> · PHP <?= PHP_VERSION ?><a href="https://github.com/syumai/go-php">go-php ↗</a></footer>
</html>
