// Exercise the embedded UI against a temporary, loopback-only OpenList server.
const { chromium } = require('playwright')
const assert = require('node:assert/strict')
const host = 'http://127.0.0.1:16526'

async function check(browser, legacy) {
  const page = await browser.newPage()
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
