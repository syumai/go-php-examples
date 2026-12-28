@extends('layout')
@section('title', $walk['name'])
@section('content')
    <a href="/">← All walks</a>
    <div class="split">
        <section>
            @include('scene')
            <span class="label">{{ $walk['minutes'] }} min on foot</span>
            <h1>{{ $walk['name'] }}</h1>
            <p>{{ $walk['subtitle'] }}</p>
            <a class="button" href="{{ route('plan', ['walk' => $slug], false) }}">Plan this walk →</a>
        </section>
        <ol>
            @foreach ($walk['stops'] as [$offset, $name, $note])
                <li>
                    <span class="label">{{ $offset ? $offset.' min' : 'Start' }}</span>
                    <h2>{{ $name }}</h2>
                    <p>{{ $note }}</p>
                </li>
            @endforeach
        </ol>
    </div>
@endsection
