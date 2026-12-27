// Exercise the embedded UI against a temporary, loopback-only OpenList server.
const { chromium } = require('playwright')
const assert = require('node:assert/strict')
const host = 'http://127.0.0.1:16526'

async function check(browser, legacy) {
  const page = await browser.newPage()
  // Emulate an embedded browser that cannot open new tabs.
  await page.addInitScript(() => {
    window.open = () => null
    document.addEventListener('click', event => {
      if (event.target.closest('a[target="_blank"]')) event.preventDefault()
    }, true)
  })
  page.on("pageerror", err => console.error("Browser error", err.name, err.message.slice(0, 180)))
  const scripts = []
  page.on('request', req => {
    if (req.resourceType() === 'script') scripts.push(req.url())
  })
  await page.route('**/*', async route => {
    const req = route.request()
    if (!req.url().startsWith(host + '/')) return route.abort()
    if (!legacy || !req.isNavigationRequest()) return route.continue()
    // Simulate failing Vite's feature probe and prevent the modern entry loading.
    const response = await route.fetch()
    const body = (await response.text())
      .replace('window.__vite_is_modern_browser=true', 'window.__vite_is_modern_browser=false')
      .replace('"type":"module"', '"type":"skip"')
    await route.fulfill({ response, body })
  })
  await page.goto(host + '/@login', { waitUntil: 'domcontentloaded' })
  const password = page.locator('input[type=password]').first()
  await password.waitFor()
  assert.equal(scripts.some(url => url.includes('/index-legacy-')), legacy)
  await page.locator('input').first().fill('admin')
  await password.fill(process.env.TEST_PW)
  const login = page.waitForResponse(r => r.url().endsWith('/api/auth/login/hash'))
  await password.press('Enter')
  assert.equal((await (await login).json()).code, 200)
  await page.getByText('资料', { exact: true }).first().waitFor()
  console.log(legacy ? 'legacy' : 'modern', 'login and listing OK')
  const filename = '测试 #1.bin'
  const verifyDownload = async trigger => {
    const [download] = await Promise.all([
      page.waitForEvent('download', { timeout: 10000 }),
      trigger()
    ])
    assert.equal(download.suggestedFilename(), filename)
    assert.equal(await download.failure(), null)
    assert.equal(require('node:fs').readFileSync(await download.path(), 'utf8'), 'content\n')
  }
  await page.getByText('资料', { exact: true }).first().click()
  const file = page.getByText(filename, { exact: true }).first()
  await file.click({ button: 'right' })
  await verifyDownload(() => page.getByText('Download', { exact: true }).last().click())
  await file.click()
  const button = page.locator('a[download]').filter({ hasText: 'Download' })
  await button.waitFor()
  await verifyDownload(() => button.click())
  console.log(legacy ? 'legacy' : 'modern', 'menu and detail downloads OK')
  await page.close()
}

;(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROMIUM || '/usr/bin/chromium' })
  try {
    await check(browser, false)
    await check(browser, true)
  } finally {
    await browser.close()
  }
})()
