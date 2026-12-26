<!doctype html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Tokyo on foot</title>
    <style>
        body { margin: 0; color: #213f39; background: #faf8ef; font: 17px/1.55 system-ui, sans-serif; }
        main { max-width: 46rem; margin: auto; padding: 7vh 6vw 3rem; }
        small, time { font: 600 .83rem/1.4 monospace; letter-spacing: .06em; }
        small { text-transform: uppercase; color: #ad421f; }
        h1 { margin: .2em 0 .45em; font: 500 clamp(3rem,9vw,6rem)/1 Georgia,serif; letter-spacing: -.045em; }
        nav { display: flex; flex-wrap: wrap; gap: .6rem; margin-bottom: 2rem; }
        a { color: inherit; text-underline-offset: .22em; }
        nav a { padding: .42rem .95rem; border-radius: 2rem; border: 1px solid; text-decoration: none; }
        nav a[aria-current], nav a:hover { background: #213f39; color: #fff; }
        article { border-top: 1px solid #a9b6a7; padding: 1.25rem 0; }
        h2 { font: 500 2rem Georgia, serif; margin: 0; }
        time { float: right; margin-top: .6rem; }
        p { margin: .5rem 0; }
        footer { margin-top: 2rem; font-size: .9rem; }
    </style>
</head>
<body>
<main>
    <small>Neighbourhood walks / Tokyo</small>
    <h1>Tokyo on foot</h1>
    <nav aria-label="Time available">
        @foreach ([40, 60, 90] as $limit)
            <a href="?minutes={{ $limit }}" @if ($minutes === $limit) aria-current="page" @endif>Up to {{ $limit }} min</a>
        @endforeach
    </nav>
    @forelse ($walks as $slug => $walk)
        <article>
            <time>{{ $walk['minutes'] }} min</time>
            <h2>{{ $walk['name'] }}</h2>
            <p>{{ $walk['route'] }}</p>
            <a href="/api/walks/{{ $slug }}">View JSON</a>
        </article>
    @empty
        <p>No walks in this time range. Try a longer walk.</p>
    @endforelse
    <footer>Laravel {{ app()->version() }} · PHP {{ PHP_VERSION }} · go-php</footer>
</main>
</body>
</html>
