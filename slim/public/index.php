<?php
$rides = require dirname(__DIR__) . '/rides.php';
$app = Slim\Factory\AppFactory::create();
$app->addBodyParsingMiddleware();
$app->get('/', function ($request, $response) use ($rides) {
    $response->getBody()->write(json_encode($rides));
    return $response->withHeader('Content-Type', 'application/json');
});
$app->post('/plan', function ($request, $response) use ($rides) {
    $minutes = $request->getParsedBody()['minutes'] ?? null;
    $ok = is_int($minutes) && $minutes > 0;
    $result = $ok ? array_filter($rides, fn($ride) => $ride['minutes'] <= $minutes)
                  : ['error' => 'Expected a positive integer'];
    $response->getBody()->write(json_encode((object) $result));
    return $response->withHeader('Content-Type', 'application/json')->withStatus($ok ? 200 : 422);
});
$app->addErrorMiddleware(false, false, false);
$app->run();
