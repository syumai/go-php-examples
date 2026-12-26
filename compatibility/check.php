<?php

declare(strict_types=1);

require __DIR__.'/vendor/autoload.php';

$checks = require __DIR__.'/cases.php';
if ($argc === 1) {
    echo json_encode(array_map(fn ($case) => $case[0], $checks), JSON_THROW_ON_ERROR);
    exit;
}
try {
    if ($checks[$argv[1]][1]() !== true) {
        throw new RuntimeException('Unexpected result');
    }
    echo "PASS\n";
} catch (Throwable $e) {
    fwrite(STDERR, get_class($e).': '.$e->getMessage()."\n");
    exit(1);
}
