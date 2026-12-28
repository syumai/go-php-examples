<!doctype html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>@yield('title') · Tokyo on foot</title>
    <style>
        * { box-sizing: border-box; }
        body { margin: 0; color: #183d37; background: #faf7ed; font: 17px/1.55 system-ui, sans-serif; }
        header, main, footer { width: min(92%, 66rem); margin: auto; }
        header, nav, footer, .row { display: flex; align-items: center; flex-wrap: wrap; gap: .8rem 1.5rem; }
        header, footer, .row { justify-content: space-between; }
        header { border-bottom: 1px solid; padding: 1.35rem 0; }
        header a, .filters a, .card { text-decoration: none; }
        .brand { font: bold 1.5rem Georgia, serif; letter-spacing: -.05em; }
        .brand::before { content: ''; display: inline-block; background: #d34d2a; width: .75em; height: .75em; border-radius: 50%; margin-right: .35em; }
        header nav { font-size: .95rem; font-weight: 600; }
        header nav a[aria-current], header nav a:hover { text-decoration: underline 2px #cf4b28; }
        main { padding: clamp(2rem,5vw,4rem) 0; }
        footer { border-top: 1px solid #aab9ad; padding: 1.25rem 0; font-size: .85rem; }
        a { color: inherit; text-underline-offset: .3em; }
        h1,h2 { font: 500 2.2rem/1.08 Georgia, serif; letter-spacing: -.04em; margin: .3em 0; }
        h1 { font-size: clamp(3rem,7.3vw,5.4rem); }
        p { margin: .4rem 0 1.25rem; max-width: 40rem; }
        .label, time { color: #a73517; font: 600 .86rem/1.4 monospace; letter-spacing: .07em; text-transform: uppercase; }
        .filters { gap: .45rem; }
        .filters a { border: 1px solid #9ba9a1; border-radius: 3em; padding: .35rem .85rem; font-size: .93rem; }
        .filters a[aria-current], .filters a:hover, .button { background: #183d37; color: #fff; }
        .button { display: inline-block; font: inherit; font-weight: 600; padding: .8em 1.3em; border: 0; border-radius: .35em; text-decoration: none; cursor: pointer; }
        .button:hover { background: #a73517; }
        .grid { display: grid; grid-template-columns: repeat(3,1fr); gap: 2rem 1.4rem; margin-top: 2.25rem; }
        .card { border-bottom: 1px solid #94a79f; padding-bottom: 1rem; }
        .card:hover h2, .card:focus h2 { text-decoration: underline; }
        .card p { font-size: .98rem; margin-bottom: .5rem; }
        svg { width: 100%; height: auto; display: block; border-radius: .5rem; margin-bottom: 1.1rem; }
        .split { display: grid; grid-template-columns: 1fr 1fr; gap: 6%; align-items: start; margin: 1.6rem 0; }
        ol { padding: 0; margin: 0; list-style: none; }
        li { border-top: 1px solid #94a79f; padding: 1.1rem 0 .65rem; }
        label { font-weight: 600; }
        select, input { display: block; width: 100%; font: inherit; color: inherit; padding: .7rem; border: 1px solid #63786c; border-radius: .3rem; margin: .4rem 0 1.35rem; background: white; }
        [role=alert] { border-left: 4px solid; color: #982e19; padding-left: 1em; }
        @media(max-width: 760px) {
            header, main, footer { width: 89%; }
            .grid, .split { grid-template-columns: 1fr; gap: 2rem; }
            .filters a { padding: .35rem .64rem; }
        }
        @media print { header, footer, nav, .button, svg { display: none; } .split { display: block; } }
    </style>
</head>
<body>
<header>
    <a class="brand" href="/">Tokyo on foot</a>
    <nav aria-label="Main">
        <a href="/" @if(request()->routeIs('walks.*')) aria-current="page" @endif>Walks</a>
        <a href="/plan" @if(request()->routeIs('plan', 'itinerary')) aria-current="page" @endif>Plan a walk</a>
    </nav>
</header>
<main>@yield('content')</main>
<footer>
    <span>Tokyo on foot · Japan</span>
    <span>Laravel {{ app()->version() }} · PHP {{ PHP_VERSION }} · go-php</span>
</footer>
</body>
</html>
