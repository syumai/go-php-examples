<?php
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\Routing\Matcher\UrlMatcher;
use Symfony\Component\Routing\RequestContext;
use Symfony\Component\Routing\Route;
use Symfony\Component\Routing\RouteCollection;
use Symfony\Component\Routing\Exception\ResourceNotFoundException;

$rides = require dirname(__DIR__) . '/rides.php';
$request = Request::createFromGlobals();
$routes = new RouteCollection();
$routes->add('ride', new Route('/{id}', ['id' => 'river']));
$matcher = new UrlMatcher($routes, (new RequestContext())->fromRequest($request));
try {
    $id = $matcher->match($request->getPathInfo())['id'];
    if (!isset($rides[$id])) {
        throw new ResourceNotFoundException();
    }
    $twig = new Twig\Environment(new Twig\Loader\FilesystemLoader(__DIR__));
    $html = $twig->render('ride.html.twig', ['ride' => $rides[$id], 'rides' => $rides]);
    (new Response($html))->send();
} catch (ResourceNotFoundException) {
    (new Response('Unknown ride', 404))->send();
}
