// Sequential, anonymous requests. Consume each body before starting the next.
import assert from 'node:assert/strict'
import { performance } from 'node:perf_hooks'

const { WP_URL, WP_BENCH_POST } = process.env
assert.equal(new URL(WP_URL).origin, WP_URL, 'Set WP_URL to a site origin')
const paths = ['/']
if (WP_BENCH_POST) {
  assert.match(WP_BENCH_POST, /^[1-9][0-9]*$/)
  paths.push('/?p=' + WP_BENCH_POST)
}
paths.push('/?rest_route=/wp/v2/posts', '/wp-includes/css/dashicons.min.css?ver=6.9.1', '/wp-login.php')
for (const path of paths) {
  const times = []
  for (let i = 0; i < 6; i++) {
    const start = performance.now()
    const r = await fetch(WP_URL + path, { redirect: 'error', signal: AbortSignal.timeout(45000) })
    const ms = Math.round(performance.now() - start)
    assert.equal(r.status, 200, path)
    const body = await r.arrayBuffer()
    assert.ok(body.byteLength > 0)
    if (i) times.push(ms)
    console.log(path, ms, 'ms', r.headers.get('x-vercel-cache'), r.headers.get('server-timing'))
  }
  console.log('median', path, times.sort((a, b) => a - b)[2], 'ms')
}
