// Retakes the README, website and social card images from pages/ (run `make demo` first).
//   npm i --no-save playwright-core && CHROME=/path/to/chrome node scripts/screenshots.mjs
// Needs cwebp. Fails when a page shows an error instead of its content.
import { readFile } from 'node:fs/promises'
import { execFileSync } from 'node:child_process'
import { extname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const root = fileURLToPath(new URL('..', import.meta.url))
const types = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.webp': 'image/webp', '.png': 'image/png', '.woff2': 'font/woff2', '.txt': 'text/plain' }
// Served from disk under the site's own address, which the page shows in its commands.
const base = 'https://homecloud.drk1rd.com'
const serve = async (route) => {
  const url = new URL(route.request().url())
  if (url.origin !== base) return route.abort() // no analytics
  const p = decodeURIComponent(url.pathname).replace(/\/$/, '/index.html')
  try {
    await route.fulfill({ body: await readFile(join(root, 'pages', p)), contentType: types[extname(p)] ?? 'application/octet-stream' })
  } catch { await route.fulfill({ status: 404, body: '' }) }
}

const browser = await chromium.launch({ executablePath: process.env.CHROME })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1.5, colorScheme: 'dark', reducedMotion: 'reduce' })
await ctx.route('**/*', serve)
await ctx.addInitScript(() => localStorage.setItem('theme', 'dark'))

const png = (name) => join(root, 'docs/images', `${name}.png`)

// Console pages: [image, page, link to open, tab to open, also a website image]
const pages = [
  ['console-home', '/demo/', null, null, true],
  ['ec2-instances', '/demo/ec2/', null, null, true],
  ['lambda-function', '/demo/lambda/', 'shop-api-handler', null, true],
  ['s3-bucket', '/demo/s3/', 'shop-assets-prod', null, false],
  ['iam-role', '/demo/iam/roles/', 'shop-api-role', null, false],
  ['dynamodb-table', '/demo/dynamodb/', 'shop-orders', 'Explore items', true],
  ['cloudwatch', '/demo/cloudwatch/', null, null, true],
]
await Promise.all(pages.map(async ([name, path, link, tab, web]) => {
  const page = await ctx.newPage()
  await page.goto(base + path)
  if (link) await page.getByRole('link', { name: link, exact: true }).first().click()
  if (tab) await page.getByRole('tab', { name: tab }).click()
  await page.addStyleTag({ content: '[role=note]{display:none!important}' }) // the demo banner
  await page.waitForTimeout(2500)
  const text = await page.innerText('body')
  if (/cannot be found|not found|something went wrong|Retry/i.test(text)) throw new Error(`${name}: the page shows an error`)
  await page.mouse.move(0, 899)
  await page.screenshot({ path: png(name) })
  if (web) execFileSync('cwebp', ['-quiet', '-q', '82', '-resize', '1600', '1000', png(name), '-o', join(root, 'pages/images', `${name}.webp`)])
  await page.close()
}))

// The landing page shows the images above.
const landing = await ctx.newPage()
await landing.goto(base + '/')
await landing.waitForTimeout(2500)
await landing.screenshot({ path: png('landing') })

// Social card, 1200x630.
const version = (await readFile(join(root, 'CHANGELOG.md'), 'utf8')).match(/^## (\d+\.\d+\.\d+)/m)[1]
const card = await browser.newPage({ viewport: { width: 1200, height: 630 } })
await card.route('**/*', serve)
await card.goto(base + '/404.html')
await card.setContent(`<!doctype html><base href="${base}/"><style>
@font-face{font-family:G;src:url(/fonts/geist.woff2);font-weight:100 900}@font-face{font-family:M;src:url(/fonts/geist-mono.woff2);font-weight:100 900}
*{box-sizing:border-box;margin:0}body{width:1200px;height:630px;overflow:hidden;position:relative;font-family:G;color:#fafafa;background:radial-gradient(620px 420px at 250px 0,rgba(255,122,46,.36),transparent 70%),#09090b}
.l{position:absolute;left:72px;top:64px;width:530px}.b{display:flex;align-items:center;gap:14px;font-size:29px;font-weight:500}.b img{width:44px}
h1{font-size:77px;line-height:.98;letter-spacing:-.045em;font-weight:600;margin-top:64px}p{margin-top:42px;font-size:23px;line-height:1.45;color:#a1a1aa}p b{color:#fafafa;font-weight:500}
.t{display:flex;gap:10px;margin-top:40px;font:500 17px M}.t span{border:1px solid rgba(255,255,255,.2);border-radius:8px;padding:6px 13px;background:rgba(255,255,255,.04);color:#d4d4d8}.t .v{color:#ffa36b;border-color:rgba(255,122,46,.5);background:rgba(255,122,46,.14)}
.w{position:absolute;left:640px;top:92px;width:960px;border:1px solid rgba(255,255,255,.14);border-radius:14px;overflow:hidden;background:#141417;transform:perspective(1800px) rotateY(-9deg);transform-origin:left;box-shadow:0 30px 90px #000}.w i{display:inline-block;width:11px;height:11px;border-radius:50%;background:#3f3f46;margin:13px 0 9px 9px}.w img{display:block;width:100%}
</style><div class=l><div class=b><img src="/favicon.svg">HomeCloud</div><h1>Your own AWS, on your own machine.</h1><p>Terraform, the AWS CLI and SDKs, with <b>real containers and VMs</b> behind every API.</p><div class=t><span class=v>v${version}</span><span>~30 services</span><span>AGPL-3.0</span></div></div><div class=w><i></i><i></i><i></i><img src="/images/console-home.webp"></div>`)
await card.evaluate(() => document.fonts.ready)
await card.waitForTimeout(500)
await card.screenshot({ path: join(root, 'pages/images/og.png') })

await browser.close()
