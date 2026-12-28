<?php

namespace App\Http\Controllers;

use Carbon\CarbonImmutable;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Collection;
use Illuminate\Validation\Rule;
use Illuminate\View\View;

final class WalkController
{
    private function walks(): Collection
    {
        return collect(config('walks'))->map(function (array $walk) {
            $stops = $walk['stops'];
            return $walk + [
                'minutes' => $stops[array_key_last($stops)][0],
                'route' => implode(' → ', array_column($stops, 1)),
            ];
        });
    }

    public function index(Request $request): View
    {
        $minutes = $request->integer('minutes', 90);
        return view('walks', [
            'minutes' => $minutes,
            'walks' => $this->walks()->where('minutes', '<=', $minutes),
        ]);
    }

    public function detail(string $slug): View
    {
        $walk = $this->walks()->get($slug);
        abort_unless($walk, 404);
        return view('detail', compact('slug', 'walk'));
    }

    public function planner(Request $request): Response
    {
        return $this->form($request);
    }

    private function form(Request $request, array $messages = []): Response
    {
        return response()->view('planner', [
            'walks' => $this->walks(),
            'selected' => $request->query('walk'),
            'start' => $request->query('start', '10:00'),
            'pause' => $request->query('pause', '15'),
            'messages' => $messages,
        ], $messages ? 422 : 200);
    }

    public function itinerary(Request $request): View|Response
    {
        $walks = $this->walks();
        $validator = validator($request->query(), [
            'walk' => ['required', 'string', Rule::in($walks->keys()->all())],
            'start' => ['required', 'date_format:H:i'],
            'pause' => ['required', 'integer', Rule::in([0, 15, 30])],
        ]);
        if ($validator->fails()) {
            return $this->form($request, $validator->errors()->all());
        }

        $params = $validator->validated();
        $slug = $params['walk'];
        $walk = $walks[$slug];
        $start = CarbonImmutable::createFromFormat('!H:i', $params['start'], 'Asia/Tokyo');
        $pause = (int) $params['pause'];
        $schedule = [];
        foreach ($walk['stops'] as $i => [$offset, $name, $note]) {
            $elapsed = $offset + ($i > 1 ? $pause : 0);
            $when = $start->addMinutes($elapsed);
            $schedule[] = [$when->format('H:i').($when->isSameDay($start) ? '' : ' +1 day'), $name, $note];
        }

        return view('itinerary', compact('slug', 'walk', 'schedule', 'pause', 'params'));
    }

    public function show(string $slug): JsonResponse
    {
        $walk = $this->walks()->get($slug);
        if (!$walk) {
            return new JsonResponse(['message' => 'Walk not found'], 404);
        }
        return new JsonResponse(collect($walk)->only(['name', 'minutes', 'route']));
    }

    public function plan(Request $request): JsonResponse
    {
        $validator = validator($request->all(), [
            'minutes' => ['required', 'integer', 'between:1,180'],
        ]);
        if ($validator->fails()) {
            return new JsonResponse(['errors' => $validator->errors()], 422);
        }
        $walks = $this->walks()->where('minutes', '<=', $request->integer('minutes'));
        return new JsonResponse(['walks' => $walks->keys()]);
    }
}
