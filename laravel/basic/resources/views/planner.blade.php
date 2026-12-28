@extends('layout')
@section('title', 'Plan a walk')
@section('content')
    <div class="split">
        <section>
            <span class="label">Itinerary planner</span>
            <h1>Plan a walk</h1>
            <p>Pick a starting time in Tokyo. Add a break at the second stop for a snack or a look around.</p>
            <a href="/">Compare walks →</a>
        </section>
        <form action="{{ route('itinerary', [], false) }}" method="get">
            @if ($messages)
                <div role="alert">
                    @foreach ($messages as $message)
                        <p>{{ $message }}</p>
                    @endforeach
                </div>
            @endif
            <label for="walk">Neighbourhood</label>
            <select id="walk" name="walk" required>
                <option value="">Choose a walk</option>
                @foreach ($walks as $slug => $walk)
                    <option value="{{ $slug }}" @selected($selected === $slug)>{{ $walk['name'] }} · {{ $walk['minutes'] }} min</option>
                @endforeach
            </select>
            <label for="start">Start time in Tokyo</label>
            <input id="start" type="time" name="start" value="{{ is_string($start) ? $start : '' }}" required>
            <label for="pause">Break at the second stop</label>
            <select id="pause" name="pause" required>
                @foreach ([0,15,30] as $length)
                    <option value="{{ $length }}" @selected($pause === (string) $length)>{{ $length ? $length.' minutes' : 'No break' }}</option>
                @endforeach
            </select>
            <button class="button" type="submit">View itinerary →</button>
        </form>
    </div>
@endsection
