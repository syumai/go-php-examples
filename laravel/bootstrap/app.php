<?php

use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Exceptions;
use Illuminate\Http\JsonResponse;
use Symfony\Component\HttpKernel\Exception\HttpExceptionInterface;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(using: static function () {
        // Load stateless routes without the web session and cookie middleware.
        require base_path('routes/web.php');
    })
    ->withMiddleware()
    ->withExceptions(function (Exceptions $exceptions) {
        $exceptions->render(function (Throwable $error) {
            $status = $error instanceof HttpExceptionInterface ? $error->getStatusCode() : 500;

            return new JsonResponse(['message' => JsonResponse::$statusTexts[$status] ?? 'Error'], $status);
        });
    })
    ->create();
