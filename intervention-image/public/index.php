<?php
use Intervention\Image\ImageManager;
use Intervention\Image\Geometry\Factories\RectangleFactory;

$rides = require dirname(__DIR__) . '/rides.php';
$image = ImageManager::gd()->create(720, 210)->fill('#f6f3e9');
$y = 20;
foreach ($rides as $ride) {
    $image->drawRectangle(210, $y, function (RectangleFactory $bar) use ($ride) {
        $bar->size($ride['km'] * 20, 40);
        $bar->background('#12665b');
    });
    $image->text($ride['name'] . ' / ' . $ride['km'] . ' km', 16, $y + 12, function ($font) {
        $font->color('#123a32');
        $font->size(3);
    });
    $y += 60;
}
header('Content-Type: image/png');
echo $image->toPng();
