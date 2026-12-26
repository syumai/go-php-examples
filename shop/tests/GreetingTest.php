<?php
require __DIR__ . '/../src/greeting.php';
if (greet('PHP') !== 'Hello, PHP!') {
    exit(1);
}
