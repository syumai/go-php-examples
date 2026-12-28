@extends('layout')
@section('title', 'Neighbourhood walks')
@section('content')
    <span class="label">Tokyo walking guide</span>
    <div class="row">
        <h1>Choose a walk</h1>
        <nav class="filters" aria-label="Time available">
            @foreach ([40, 60, 90] as $limit)
                <a href="/?minutes={{ $limit }}" @if ($minutes === $limit) aria-current="page" @endif>Up to {{ $limit }} min</a>
            @endforeach
        </nav>
    </div>
    <div class="grid">
        @forelse ($walks as $slug => $walk)
            <a class="card" href="{{ route('walks.detail', $slug, false) }}">
                @include('scene')
                <span class="label">{{ $walk['minutes'] }} min on foot</span>
                <div class="row"><h2>{{ $walk['name'] }}</h2><span aria-hidden="true">↗</span></div>
                <p>{{ $walk['subtitle'] }}</p>
            </a>
        @empty
            <p>No walks in this time range. <a href="/">Show all walks</a></p>
        @endforelse
    </div>
@endsection
