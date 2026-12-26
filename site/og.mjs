// Draws the social image of each guide, docs page and hub into pages/images/og/.
//   CHROME=/path/to/chrome node site/og.mjs     (needs playwright-core)
// Run it after `node site/build.mjs`, then build again so that the pages use the images.
import { createRequire } from 'node:module'
import { readFileSync, readdirSync, mkdirSync, existsSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
const { chromium } = createRequire(process.env.PLAYWRIGHT ?? import.meta.url)('playwright-core')
const root = fileURLToPath(new URL('../pages', import.meta.url))
const font = readFileSync(join(root, 'fonts/geist.woff2')).toString('base64')
const mark = readFileSync(join(root, 'favicon.svg'), 'utf8')
const dirs = [...readdirSync(root), ...readdirSync(join(root, 'docs')).map((d) => `docs/${d}`)]
  .filter((d) => !['demo'].includes(d) && statSync(join(root, d)).isDirectory() && existsSync(join(root, d, 'index.html')))
mkdirSync(join(root, 'images/og'), { recursive: true })
const browser = await chromium.launch({ executablePath: process.env.CHROME })
const page = await browser.newPage({ viewport: { width: 1200, height: 630 } })
for (const d of dirs) {
  const html = readFileSync(join(root, d, 'index.html'), 'utf8')
  const pick = (re) => html.match(re)?.[1] ?? ''
  const h1 = pick(/<h1>(.*?)<\/h1>/)
  await page.setContent(`<style>@font-face{font-family:G;src:url(data:font/woff2;base64,${font});font-weight:100 900}
*{margin:0;box-sizing:border-box}body{width:1200px;height:630px;padding:72px 80px;font-family:G;color:#fafafa;background:#09090b radial-gradient(ellipse 900px 520px at 100% 0,#f9731633,transparent 70%);display:flex;flex-direction:column}
.b{display:flex;align-items:center;gap:18px;font-size:32px;font-weight:600;letter-spacing:-.03em}.b svg{width:52px;height:52px}
h1{margin-top:auto;font-size:${h1.length > 42 ? 68 : 82}px;line-height:1.04;letter-spacing:-.045em;font-weight:600;max-width:1000px;text-wrap:balance}
p{margin-top:26px;font-size:28px;line-height:1.4;color:#a1a1aa;max-width:980px}
.u{margin-top:44px;font-size:23px;color:#fb923c}</style><div class="b">${mark}HomeCloud</div><h1>${h1}</h1><p>${pick(/<meta name="description" content="(.*?)">/).split(/(?<=[.:?]) /)[0].replace(/:$/, '')}</p><div class="u">homecloud.drk1rd.com</div>`)
  await page.evaluate(() => document.fonts.ready)
  await page.screenshot({ path: join(root, `images/og/${d.replace('/', '-')}.jpg`), type: 'jpeg', quality: 82 })
}
await browser.close()
console.log(`${dirs.length} images`)
