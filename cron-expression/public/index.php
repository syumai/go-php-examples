<?php
use Cron\CronExpression;

require dirname(__DIR__) . '/vendor/autoload.php';
header('Content-Type: application/json');
$expression = $_GET['schedule'] ?? '0 9 * * MON-FRI';
if (!is_string($expression) || !CronExpression::isValidExpression($expression)) {
    http_response_code(422);
    echo json_encode(['error' => 'Invalid cron expression']);
    return;
}
$zone = new DateTimeZone('Asia/Tokyo');
$start = new DateTimeImmutable('2026-12-25 09:00', $zone);
$next = (new CronExpression($expression))->getMultipleRunDates(3, $start, timeZone: $zone->getName());
echo json_encode(array_map(fn($date) => $date->format(DATE_ATOM), $next), JSON_PRETTY_PRINT);
