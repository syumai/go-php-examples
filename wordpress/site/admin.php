require_once ABSPATH.'wp-admin/includes/admin.php';
// Go authenticated this request and checked the CSRF token before PHP ran.
$current_user = new WP_User((object)[
    'ID'=>1, 'user_login'=>'admin', 'display_name'=>'Editor', 'user_email'=>'',
    'user_nicename'=>'editor', 'user_url'=>'', 'user_registered'=>'2026-01-01 00:00:00',
]);
$current_user->allcaps = ['read'=>true, 'publish_posts'=>true, 'edit_posts'=>true];
if (!current_user_can('publish_posts')) throw new RuntimeException('Publishing denied');
if ($request->title !== '') {
    $id = wp_insert_post(wp_slash([
        'post_title'=>$request->title,
        'post_content'=>$request->body,
        'post_excerpt'=>wp_trim_words($request->body, 24),
        'post_type'=>'post',
        'post_status'=>'publish',
        'post_author'=>1,
        'comment_status'=>'closed',
        'ping_status'=>'closed',
    ]), true);
    if (is_wp_error($id)) throw new RuntimeException($id->get_error_message());
    echo 'PUBLISHED:'.$id;
    return;
}

$pagenow = 'admin.php';
$menu = $submenu = [];
$title = 'Add Post';
$hook_suffix = add_menu_page('Add Post', 'Add Post', 'publish_posts', 'journal', function() use ($request) {
    ?>
    <div class="wrap">
        <h1>Add Post</h1>
        <form method="post" action="/wp-admin" id="post">
            <input type="hidden" name="csrf" value="<?= esc_attr($request->token) ?>">
            <div id="poststuff">
                <div id="titlediv"><label class="screen-reader-text" for="title">Title</label>
                    <input type="text" id="title" name="post_title" placeholder="Add title" maxlength="500" required>
                </div>
                <div class="postbox">
                    <h2><label for="content">Content</label></h2>
                    <div class="inside">
                    <?php wp_editor('', 'content', [
                        'media_buttons'=>false, 'tinymce'=>false, 'quicktags'=>false,
                        'textarea_rows'=>15, 'textarea_name'=>'content',
                    ]); ?>
                    <p class="description">Plain text. Leave a blank line between paragraphs.</p>
                    </div>
                </div>
                <div class="actions"><a href="/">View journal</a>
                    <?php submit_button('Publish', 'primary large', 'publish', false); ?>
                </div>
            </div>
        </form>
    </div>
    <?php
});
set_current_screen($hook_suffix);
add_action('admin_head', function() {
    echo '<style>', file_get_contents(ABSPATH.'wp-includes/css/buttons.min.css');
    foreach (['common','forms','admin-menu','edit'] as $css) echo file_get_contents(ABSPATH."wp-admin/css/$css.min.css");
    echo 'html.wp-toolbar{padding-top:0}#wpcontent{max-width:1000px;padding:24px}
        #adminmenu .wp-menu-image:before{content:"+";color:white;font:22px system-ui}
        #adminmenu .menu-top a{background:#2271b1;color:white}
        #adminmenu{margin-top:72px}#adminmenu:before{content:"Field Notes";position:absolute;top:-50px;left:14px;color:white;font:bold 19px Georgia}
        #adminmenu #collapse-button{display:none}
        #screen-meta-links,#wp-auth-check-wrap,#wpadminbar{display:none}
        @media(max-width:960px){#adminmenumain{display:none}#wpcontent,#wpfooter{margin-left:0}}#titlediv{margin-bottom:18px}#content{width:100%;font:17px/1.65 Georgia;padding:16px}
        .actions{display:flex;align-items:center;justify-content:space-between}
        #poststuff{min-width:0}.wrap{margin:0}#wpbody-content{padding-bottom:72px}</style>';
});
// Only the server-rendered editor is exposed. No external scripts or styles.
ob_start();
require ABSPATH.'wp-admin/admin-header.php';
do_action($hook_suffix);
require ABSPATH.'wp-admin/admin-footer.php';
$html = str_replace("href='admin.php?page=journal'", "href='/wp-admin'", ob_get_clean());
echo preg_replace('~<script\b[^>]*>.*?</script>|<link\b[^>]*>~is', '', $html);
