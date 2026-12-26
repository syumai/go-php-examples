<?php

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\View\View;

final class WalkController
{
    private const WALKS = [
        'yanaka' => ['name' => 'Yanaka', 'minutes' => 35, 'route' => 'Nippori Station → Yanaka Ginza → Nezu Shrine'],
        'kanda' => ['name' => 'Kanda', 'minutes' => 50, 'route' => 'Hijiri Bridge → Kanda Myojin → Jimbocho'],
        'sumida' => ['name' => 'Sumida', 'minutes' => 75, 'route' => 'Kuramae → Azuma Bridge → Sumida Park'],
    ];

    public function index(Request $request): View
    {
        $minutes = $request->integer('minutes', 90);

        return view('walks', [
            'minutes' => $minutes,
            'walks' => collect(self::WALKS)->where('minutes', '<=', $minutes),
        ]);
    }

    public function show(string $slug): JsonResponse
    {
        if (!isset(self::WALKS[$slug])) {
            return new JsonResponse(['message' => 'Walk not found'], 404);
        }

        return new JsonResponse(self::WALKS[$slug]);
    }

    public function plan(Request $request): JsonResponse
    {
        $validator = validator($request->all(), [
            'minutes' => ['required', 'integer', 'between:1,180'],
        ]);
        if ($validator->fails()) {
            return new JsonResponse(['errors' => $validator->errors()], 422);
        }

        $walks = collect(self::WALKS)->where('minutes', '<=', $request->integer('minutes'));

        return new JsonResponse(['walks' => $walks->keys()]);
    }
}
