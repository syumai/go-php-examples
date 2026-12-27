<?php
require dirname(__DIR__) . '/vendor/autoload.php';
$converter = new League\CommonMark\CommonMarkConverter([
    'html_input' => 'strip',
    'allow_unsafe_links' => false,
]);
$source = (string) ($_POST['source'] ?? "# Ride notes\n\nFollow the **river** north.");
?>
<!doctype html>
<title>Ride notes</title>
<main style="max-width:42rem;margin:10vh auto;font:1.1rem system-ui">

  <form method="post">
    <p><label for="source">Markdown</label></p>
    <textarea id="source" name="source" rows="8" style="width:100%"><?= htmlspecialchars($source) ?></textarea>
    <button>Preview</button>
  </form>
  <article><?= $converter->convert($source) ?></article>
</main>
