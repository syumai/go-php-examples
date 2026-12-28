@extends('layout')
@section('title', $walk['name'].' itinerary')
@section('content')
    <div class="split">
        <section>
            <span class="label">Your itinerary · Tokyo time</span>
            <h1>{{ $walk['name'] }}</h1>
            <p>{{ $walk['minutes'] + $pause }} minutes in total · {{ $walk['minutes'] }} minutes on foot</p>
            @include('scene')
            <nav aria-label="Itinerary">
                <a class="button" href="{{ route('plan', $params, false) }}">Edit plan</a>
                <a href="{{ route('walks.detail', $slug, false) }}">Walk details</a>
            </nav>
            <p>Bookmark this page or print it for the walk.</p>
        </section>
        <ol>
            @foreach ($schedule as [$time, $name, $note])
                <li>
                    <time>{{ $time }}</time>
                    <h2>{{ $name }}</h2>
                    <p>{{ $note }}</p>
                    @if ($loop->iteration === 2 && $pause)
                        <p><strong>{{ $pause }} minute break here</strong></p>
                    @endif
                </li>
            @endforeach
        </ol>
    </div>
@endsection
