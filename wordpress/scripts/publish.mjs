import assert from 'node:assert/strict'
import { chromium } from 'playwright'

const { WP_URL, WP_TEST_USER, WP_TEST_PASSWORD } = process.env
const url = new URL(WP_URL)
assert(['localhost', '127.0.0.1'].includes(url.hostname) && url.origin === WP_URL)
assert(WP_TEST_USER && WP_TEST_PASSWORD, 'Set WP_TEST_USER and WP_TEST_PASSWORD')
const browser = await chromium.launch()
try {
  const page = await browser.newPage({ baseURL: WP_URL })
  await page.route('**/*', route =>
    new URL(route.request().url()).origin === WP_URL ? route.continue() : route.abort())
  await page.goto('/wp-login.php')
  await page.fill('#user_login', WP_TEST_USER)
  await page.fill('#user_pass', WP_TEST_PASSWORD)
  await page.click('#wp-submit')
  await page.waitForURL('**/wp-admin/')
  await page.goto('/wp-admin/post-new.php')

  const title = 'A walk in 東京 ' + Date.now()
  const body = 'Published with the WordPress block editor.'
  const editor = page.frameLocator('iframe[name="editor-canvas"]')
  const heading = editor.locator('h1[contenteditable=true]')
  await heading.waitFor()
  await page.keyboard.press('Escape')
  await heading.click()
  await page.keyboard.insertText(title)
  await page.keyboard.press('Enter')
  await page.keyboard.insertText(body)
  await page.locator('button.editor-post-publish-panel__toggle').click()
  await page.locator('button.editor-post-publish-button').click()
  await page.getByText('Post published.', { exact: true }).first().waitFor()

  const guest = await browser.newContext({ baseURL: WP_URL })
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
