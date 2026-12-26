<?php
declare(strict_types=1);

require __DIR__ . '/../src/greeting.php';

if (PHP_SAPI !== 'cli') {
    header('Content-Type: text/plain; charset=utf-8');
}
echo greet($argv[1] ?? $_GET['name'] ?? 'world'), PHP_EOL;
