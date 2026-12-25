// Run with Node, Playwright and Chromium.
const { chromium } = require('playwright')
const assert = require('node:assert/strict')
;(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROMIUM || '/usr/bin/chromium' })
  try {
    const page = await browser.newPage()
    await page.setContent('<input type="search"><textarea></textarea>')
    await page.addScriptTag({ path: __dirname + '/ime.js' })
    for (const field of ['input', 'textarea']) {
      for (const end of ['before', 'after', 'blur']) {
        const events = await page.evaluate(async ({ field, end }) => {
          const el = document.querySelector(field)
          const seen = []
          el.oninput = () => seen.push(el.value)
          el.onkeydown = () => seen.push('Enter')
          const fire = type => el.dispatchEvent(new Event(type, { bubbles: true }))
          const enter = () => el.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
          const input = value => { el.value = value; fire('input') }
          input('A')
          fire('compositionstart')
          input('An')
          input('Ani')
          enter()
          if (end === 'before') fire('compositionend')
          input('A你')
          if (end !== 'before') fire(end === 'blur' ? 'blur' : 'compositionend')
          await new Promise(resolve => setTimeout(resolve, 20))
          enter()
          input('A你好')
          return seen
        }, { field, end })
        assert.deepEqual(events, ['A', 'A你', 'Enter', 'A你好'])
        console.log(field, end, 'passed')
      }
    }
  } finally {
    await browser.close()
  }
})()
