import assert from 'node:assert/strict'
import { chromium } from 'playwright'

const { WP_URL, WP_TEST_USER, WP_TEST_PASSWORD } = process.env
const url = new URL(WP_URL)
const local = ['localhost', '127.0.0.1'].includes(url.hostname)
const preview = url.protocol === 'https:' && process.env.WP_TEST_PUBLISH_ORIGIN === url.origin
assert(url.origin === WP_URL && (local || preview), 'Explicitly allow the HTTPS test origin')
assert(WP_TEST_USER && WP_TEST_PASSWORD, 'Set WP_TEST_USER and WP_TEST_PASSWORD')
const browser = await chromium.launch()
try {
  const page = await browser.newPage({ baseURL: WP_URL })
  page.setDefaultTimeout(60000)
  await page.route('**/*', route =>
    new URL(route.request().url()).origin === WP_URL ? route.continue() : route.abort())
  await page.goto('/wp-login.php')
  assert.equal(new URL(await page.locator('#loginform').getAttribute('action'), WP_URL).origin, WP_URL)
  await page.fill('#user_login', WP_TEST_USER)
  await page.fill('#user_pass', WP_TEST_PASSWORD)
  await page.click('#wp-submit')
  await page.waitForURL('**/wp-admin/')
  await page.goto('/wp-admin/post-new.php')

  const title = 'WordPress on go-php · 東京 ' + Date.now()
  const body = 'This post was written in the WordPress block editor and published through go-php.'
  const editor = page.frameLocator('iframe[name="editor-canvas"]')
  const heading = editor.locator('h1[contenteditable=true]')
  await heading.waitFor()
  // The first-run tour can appear after the editor frame is ready.
  const welcome = page.locator('.components-modal__screen-overlay')
  await page.addLocatorHandler(welcome, async () => {
    await page.keyboard.press('Escape')
  }, { times: 1 })
  await heading.click()
  await page.keyboard.insertText(title)
  await page.keyboard.press('Enter')
  await page.keyboard.insertText(body)
  await page.locator('button.editor-post-publish-panel__toggle').click()
  // Exercise invalidation by visiting both public views before the change.
  const guest = await browser.newContext({ baseURL: WP_URL })
  for (const path of ['/', '/?rest_route=/wp/v2/posts']) {
    const before = await guest.request.get(path)
    assert.equal(before.status(), 200)
    assert.ok(!(await before.text()).includes(title))
  }
  await page.locator('button.editor-post-publish-button').click()
  await page.getByText('Post published.', { exact: true }).first().waitFor()

  const posts = await guest.request.get('/?rest_route=/wp/v2/posts')
  assert.equal(posts.status(), 200)
  const post = (await posts.json()).find(p => p.title.rendered === title)
  assert.equal(post?.status, 'publish')
  const article = await guest.request.get('/?p=' + post.id)
  assert.equal(article.status(), 200)
  assert.ok((await article.text()).includes(body))
  assert.ok((await (await guest.request.get('/')).text()).includes(title))
  console.log('Verified public WordPress post', post.id)
} finally {
  await browser.close()
}
