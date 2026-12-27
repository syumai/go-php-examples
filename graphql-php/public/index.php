<?php
use GraphQL\GraphQL;
use GraphQL\Type\Definition\ObjectType;
use GraphQL\Type\Definition\Type;
use GraphQL\Type\Schema;

$rides = require dirname(__DIR__) . '/rides.php';
$ride = new ObjectType([
    'name' => 'Ride',
    'fields' => ['name' => Type::string(), 'km' => Type::int(), 'minutes' => Type::int()],
]);
$query = new ObjectType(['name' => 'Query', 'fields' => [
    'ride' => [
        'type' => $ride,
        'args' => ['id' => Type::nonNull(Type::id())],
        'resolve' => fn($root, $args) => $rides[$args['id']] ?? null,
    ],
]]);
header('Content-Type: application/json');
$input = json_decode(file_get_contents('php://input'), true);
if ($_SERVER['REQUEST_METHOD'] === 'POST' && (!is_string($input['query'] ?? null) || !is_array($input['variables'] ?? []))) {
    http_response_code(400);
    echo json_encode(['error' => 'Expected a GraphQL query']);
    return;
}
$result = GraphQL::executeQuery(new Schema(['query' => $query]),
    $input['query'] ?? '{ ride(id: "park") { name minutes } }',
    variableValues: $input['variables'] ?? null);
echo json_encode($result->toArray(), JSON_PRETTY_PRINT);
