<?php
use League\Csv\Reader;

require dirname(__DIR__) . '/vendor/autoload.php';
$rows = Reader::from(dirname(__DIR__) . '/rides.csv');
$rows->setHeaderOffset(0);
$totals = [];
foreach ($rows as $row) {
    $name = $row['route'];
    $totals[$name] = ($totals[$name] ?? 0) + (int) $row['km'];
}
arsort($totals);
header('Content-Type: application/json');
echo json_encode($totals, JSON_PRETTY_PRINT);
