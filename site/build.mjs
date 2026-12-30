// Builds the website's guides, docs, sitemap.xml and llms.txt into pages/.
//   make site
// Guides are site/guides/*.md (Markdown, HTML allowed) with a JSON block on top;
// docs pages come from docs/*.md. The header and footer are taken from
// pages/index.html, and the version from CHANGELOG.md, so there is one copy of each.
import { readFileSync, writeFileSync, mkdirSync, rmSync, readdirSync, existsSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { Marked } from 'marked'

const root = fileURLToPath(new URL('..', import.meta.url))
const read = (p) => readFileSync(join(root, p), 'utf8')
const write = (p, s) => { mkdirSync(join(root, p, '..'), { recursive: true }); writeFileSync(join(root, p), s) }
const base = 'https://homecloud.drk1rd.com'
const repo = 'https://github.com/solinode/homecloud'
const version = read('CHANGELOG.md').match(/^## (\d+\.\d+\.\d+)/m)[1]
const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')
const strip = (s) => s.replace(/<[^>]+>/g, '').replace(/&amp;/g, '&').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"').replace(/&#39;/g, "'")

// The landing page: keep its version current, and take the shared parts from it.
const landing = read('pages/index.html')
  .replace(/releases\/tag\/v\d+\.\d+\.\d+"/, `releases/tag/v${version}"`)
  .replace(/(<span class="pill-tag">)v[\d.]+/, `$1v${version}`)
  .replace(/("softwareVersion":")[\d.]+/, `$1${version}`)
write('pages/index.html', landing)
const part = (from, to) => { const a = landing.indexOf(from); return landing.slice(a, landing.indexOf(to, a) + to.length) }
const header = part('<header class="site-header">', '</header>').replace(/href="#(?!hc-mark)/g, 'href="/#')
const symbols = part('<svg width="0" height="0"', '</svg>')
const footer = part('<footer class="site-footer">', '</footer>').replace(/href="#(?!hc-mark)/g, 'href="/#')
const boot = part('<script>document.documentElement', '</script>')
const analytics = part('<script async src="https://www.googletagmanager.com', "gtag('config', 'G-SW07QRM18M');\n</script>")

// ---- Markdown ----

const shell = new Set(['sh', 'bash', 'shell', 'console'])
function highlight(code, lang) {
  let s = esc(code).replace(/&quot;/g, '"')
  if (!['sh', 'bash', 'shell', 'py', 'python', 'hcl', 'yaml', 'js', 'ts', 'json', 'go', 'java', 'ini'].includes(lang)) return s
  const slots = []
  const keep = (cls) => (m) => { slots.push(`<span class="${cls}">${m}</span>`); return `\u0000${slots.length - 1}\u0000` }
  const hash = ['sh', 'bash', 'shell', 'py', 'python', 'hcl', 'yaml', 'ini'].includes(lang)
  // Strings and comments, whichever starts first.
  s = s.replace(hash ? /'[^'\n]*'|"[^"\n]*"|(?<=^|\s)#[^\n]*/gm : /'[^'\n]*'|"[^"\n]*"|(?<=^|\s)\/\/[^\n]*/gm,
    (m) => keep(/^(#|\/\/)/.test(m) ? 'c' : 's')(m))
  if (shell.has(lang)) s = s.replace(/^(\s*)(aws|homecloud|docker|curl|sudo|tofu|terraform|cdk|npx|pulumi|psql|pytest|python3|pip|npm|ssh|brew|eval|export|for|do|done|until)(?=\s)/gm, (_, a, b) => a + keep('f')(b))
  if (['py', 'python'].includes(lang)) s = s.replace(/\b(import|from|def|return|with|as|for|in|try|except|print|assert|yield|if|not)\b/g, keep('k'))
  while (/\u0000\d+\u0000/.test(s)) s = s.replace(/\u0000(\d+)\u0000/g, (_, i) => slots[i])
  return s
}

const slugger = () => {
  const seen = {}
  return (text) => {
    const s = strip(text).toLowerCase().trim().replace(/[^\p{L}\p{N}\s_-]/gu, '').replace(/\s/g, '-')
    seen[s] = (seen[s] ?? -1) + 1
    return seen[s] ? `${s}-${seen[s]}` : s
  }
}

function markdown(src, link = (h) => h) {
  const slug = slugger()
  const toc = []
  const m = new Marked({ gfm: true })
  m.use({ renderer: {
    heading({ tokens, depth }) {
      const html = this.parser.parseInline(tokens)
      const id = slug(html)
      if (depth === 2) toc.push([id, strip(html)])
      return `<h${depth} id="${id}">${html}</h${depth}>\n`
    },
    code({ text, lang }) {
      const [l = '', ...rest] = (lang ?? '').split(' ')
      const name = rest.join(' ') || (shell.has(l) ? 'shell' : l === 'py' ? 'python' : l)
      const bar = name ? `  <div class="code-bar"><span class="file">${esc(name)}</span></div>\n` : ''
      return `<div class="code">\n${bar}<pre tabindex="0"><code>${highlight(text, l)}</code></pre>\n</div>\n`
    },
    table(t) {
      const cell = (c) => this.parser.parseInline(c.tokens)
      const head = t.header.map((c) => `<th scope="col">${cell(c)}</th>`).join('')
      const rows = t.rows.map((r) => '<tr>' + r.map((c, i) => i ? `<td>${cell(c)}</td>` : `<th scope="row">${cell(c)}</th>`).join('') + '</tr>').join('\n')
      return `<div class="g-table${t.header.length > 3 ? ' g-wide' : ''}" tabindex="0"><table><thead><tr>${head}</tr></thead><tbody>\n${rows}\n</tbody></table></div>\n`
    },
    // name@1.2.3 is a module version, not an email address.
    link({ href, tokens }) { return href.startsWith('mailto:') ? this.parser.parseInline(tokens) : `<a href="${esc(link(href))}">${this.parser.parseInline(tokens)}</a>` },
    image({ href, text }) { return `<img src="${esc(link(href))}" alt="${esc(text)}" loading="lazy">` },
  } })
  return { html: m.parse(src), toc }
}

// ---- Pages ----

const org = { '@type': 'Organization', name: 'HomeCloud', url: `${base}/`, logo: { '@type': 'ImageObject', url: `${base}/images/apple-touch-icon.png` } }
const crumbs = (trail) => ({ '@type': 'BreadcrumbList', itemListElement: trail.map(([name, path], i) => ({ '@type': 'ListItem', position: i + 1, name, item: base + path })) })

function page({ path, title, h1, description, updated, trail, eyebrow, lead, meta = [], body, toc = [], after = '', graph = [], type = 'article' }) {
  const url = base + path
  const slug = path.replace(/^\/|\/$/g, '').replace(/\//g, '-')
  const og = existsSync(join(root, `pages/images/og/${slug}.jpg`)) ? `${base}/images/og/${slug}.jpg` : `${base}/images/og.png`
  const ld = JSON.stringify({ '@context': 'https://schema.org', '@graph': [...graph.map((g) => ({ ...g, image: g['@type'] === 'TechArticle' ? og : undefined })), crumbs(trail)] }).replace(/</g, '\\u003c')
  write(`pages${path}index.html`, `<!DOCTYPE html>
<html lang="en">
<!-- Generated by site/build.mjs; edit site/guides or docs instead. -->
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${esc(title)}</title>
<meta name="description" content="${esc(description)}">
<meta name="robots" content="max-image-preview:large">
<link rel="canonical" href="${url}">
<link rel="sitemap" type="application/xml" href="/sitemap.xml">
<meta property="og:type" content="${type}">
<meta property="og:site_name" content="HomeCloud">
<meta property="og:url" content="${url}">
<meta property="og:title" content="${esc(h1)}">
<meta property="og:description" content="${esc(description)}">
<meta property="og:image" content="${og}">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="${esc(h1)}">
${updated ? `<meta property="article:modified_time" content="${updated}">\n` : ''}<meta name="twitter:card" content="summary_large_image">
<meta name="theme-color" content="#fafaf9" media="(prefers-color-scheme: light)">
<meta name="theme-color" content="#09090b" media="(prefers-color-scheme: dark)">
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<link rel="apple-touch-icon" href="/images/apple-touch-icon.png">
${boot}
<link rel="preload" href="/fonts/geist.woff2" as="font" type="font/woff2" crossorigin>
<link rel="stylesheet" href="/site.css">
<link rel="stylesheet" href="/guides.css">
${analytics}
<script type="application/ld+json">${ld}</script>
</head>
<body>
<a class="skip" href="#main">Skip to content</a>

${header}

${symbols}

<main id="main">
<article>
  <header class="g-hero">
    <div class="hero-bg" aria-hidden="true"></div>
    <div class="wrap">
      <nav aria-label="Breadcrumb">
        <ol class="crumbs">
${trail.map(([n, p], i) => `          <li>${i === trail.length - 1 ? `<span aria-current="page">${esc(n)}</span>` : `<a href="${p}">${esc(n)}</a>`}</li>`).join('\n')}
        </ol>
      </nav>
      <p class="eyebrow">${esc(eyebrow)}</p>
      <h1>${esc(h1)}</h1>
      <p class="lead">${lead}</p>
${meta.length ? `      <p class="g-meta">${meta.map((x) => `<span>${x}</span>`).join('')}</p>\n` : ''}    </div>
  </header>

  <div class="wrap g-layout${toc.length ? '' : ' g-full'}">
    <div class="prose">
${body}
    </div>
${toc.length ? `    <aside class="g-aside" aria-label="On this page">
      <nav aria-labelledby="toc-h">
        <h2 id="toc-h">On this page</h2>
        <ol>
${toc.map(([id, t]) => `          <li><a href="#${id}">${esc(t)}</a></li>`).join('\n')}
        </ol>
      </nav>
    </aside>
` : ''}  </div>
${after}</article>
</main>

${footer}

<script src="/site.js" defer></script>
</body>
</html>
`)
}

const tryBox = (g) => `<aside class="try" aria-labelledby="try-h">
  <h2 id="try-h">Try it</h2>
  <p>${g.try ?? 'HomeCloud is one binary. It needs Docker, and nothing else.'}</p>
  <div class="cmd">
    <pre><span class="prompt" aria-hidden="true">$</span><code id="cmd-try" data-script="sh">curl -fsSL ${base}/scripts/install.sh | sh</code></pre>
    <button class="copy" type="button" data-copy="cmd-try" aria-label="Copy install command"><svg class="i-copy" viewBox="0 0 16 16" aria-hidden="true"><rect x="5.5" y="5.5" width="8" height="8" rx="1.8"/><path d="M10.5 3.6V3.3a1.8 1.8 0 0 0-1.8-1.8H4.3a1.8 1.8 0 0 0-1.8 1.8v4.4a1.8 1.8 0 0 0 1.8 1.8h.3"/></svg><svg class="i-ok" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.5 8.5l3 3 6-7"/></svg></button>
  </div>
  <p class="try-note">Then <code>homecloud serve</code> and open <code>127.0.0.1:8080</code>. Windows: <code>irm ${base}/scripts/install.ps1 | iex</code></p>
  <div class="try-actions">
    <a class="btn btn-primary btn-sm" href="/demo/">Open the live demo</a>
    <a class="btn btn-ghost btn-sm" href="/docs/install-server/">Install it on a server</a>
  </div>
  <p class="sr-only" role="status" id="copy-status"></p>
</aside>`

// Guides, in the order the hub and the landing page list them.
export const groups = [
  ['run', 'Run your own cloud', 'A server at home, in a lab or on campus that speaks the AWS APIs.'],
  ['build', 'Build and test without AWS', 'Terraform, CDK, CI and single services on your own machine.'],
  ['compare', 'Compare', 'What HomeCloud is good at, and when something else is the better pick.'],
]
const guides = readdirSync(join(root, 'site/guides')).filter((f) => f.endsWith('.md')).map((f) => {
  const src = read(`site/guides/${f}`)
  const m = src.match(/^---\n([\s\S]*?)\n---\n/)
  const g = { slug: f.slice(0, -3), src: src.slice(m[0].length), ...JSON.parse(m[1]) }
  for (const k of ['title', 'h1', 'description', 'eyebrow', 'lead', 'group', 'card', 'updated', 'order']) if (g[k] === undefined) throw new Error(`${f}: ${k} is missing`)
  if (g.title.length > 62) throw new Error(`${f}: title is ${g.title.length} characters (62 at most)`)
  if (g.description.length > 160) throw new Error(`${f}: description is ${g.description.length} characters (160 at most)`)
  return g
}).sort((a, b) => a.order - b.order)
const card = (g) => `  <li><a href="/${g.slug}/"><b>${esc(g.h1)}</b><span>${esc(g.card)}</span></a></li>`

for (const g of guides) {
  const { html, toc } = g.html ? { html: g.src, toc: [...g.src.matchAll(/<h2 id="([^"]+)">(.*?)<\/h2>/g)].map((m) => [m[1], strip(m[2])]) } : markdown(g.src)
  const words = strip(html).split(/\s+/).length
  const faq = g.faq ?? []
  const faqHtml = faq.length ? `<h2 id="questions">Common questions</h2>\n${faq.map(([q, a]) => `<h3>${esc(q)}</h3>\n<p>${a}</p>`).join('\n')}\n` : ''
  if (faq.length) toc.push(['questions', 'Common questions'])
  const related = [...guides.filter((x) => x !== g && x.group === g.group), ...guides.filter((x) => x.group !== g.group)].slice(0, 6)
  page({
    path: `/${g.slug}/`, title: g.title, h1: g.h1, description: g.description, updated: g.updated, eyebrow: g.eyebrow, lead: g.lead,
    trail: [['HomeCloud', '/'], ['Guides', '/guides/'], [g.h1, `/${g.slug}/`]],
    meta: [`HomeCloud v${version}`, `Updated ${g.updated}`, `${Math.max(2, Math.round(words / 220))} min read`],
    body: html + faqHtml + tryBox(g), toc,
    after: `
  <div class="wrap">
    <section class="related" aria-labelledby="related-h">
      <h2 id="related-h">More guides</h2>
      <ul class="guide-grid">
${related.map(card).join('\n')}
      </ul>
    </section>
  </div>
`,
    graph: [
      { '@type': 'TechArticle', '@id': `${base}/${g.slug}/#article`, headline: g.h1, description: g.description, url: `${base}/${g.slug}/`, inLanguage: 'en', dateModified: g.updated, author: org, publisher: org, about: { '@type': 'SoftwareApplication', name: 'HomeCloud', applicationCategory: 'DeveloperApplication', operatingSystem: 'Linux, macOS, Windows', softwareVersion: version, url: `${base}/`, offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' } } },
      ...(faq.length ? [{ '@type': 'FAQPage', mainEntity: faq.map(([q, a]) => ({ '@type': 'Question', name: q, acceptedAnswer: { '@type': 'Answer', text: strip(a) } })) }] : []),
    ],
  })
}
const newest = guides.map((g) => g.updated).sort().at(-1)
page({
  path: '/guides/', title: 'Guides: run and build on your own cloud · HomeCloud', h1: 'Guides', type: 'website',
  description: 'Run an AWS-compatible cloud at home, in a lab or on campus, and build and test against it with Terraform, CDK, the AWS CLI and boto3.',
  eyebrow: 'Guides', lead: 'Run your own cloud, or build and test against one. It is the same program either way.',
  trail: [['HomeCloud', '/'], ['Guides', '/guides/']],
  body: groups.map(([id, t, d]) => `<h2 id="${id}">${t}</h2>\n<p>${d}</p>\n<ul class="guide-grid">\n${guides.filter((g) => g.group === id).map(card).join('\n')}\n</ul>`).join('\n'),
  graph: [{ '@type': 'CollectionPage', name: 'HomeCloud guides', url: `${base}/guides/` }],
})

// Docs: the repository's own Markdown, with links between them kept on the site.
const docs = [
  ['install-server', 'Install on a server', 'Install HomeCloud on a VPS or home server: Docker, systemd, HTTPS, firewall, DNS, backups, upgrades and KVM.', 'From a fresh server to a cloud you reach over HTTPS.'],
  ['aws-compat', 'AWS compatibility reference', 'Which AWS services and operations HomeCloud supports, how the CLI and SDKs connect, and where it differs from AWS.', 'Every service and operation, with the differences from AWS.'],
  ['compatibility', 'Terraform module compatibility', 'Nightly results of popular terraform-aws-modules run against HomeCloud: apply, a real check, a clean re-plan and destroy.', 'Which terraform-aws-modules pass, tested nightly.'],
  ['integrations', 'Tests and CI', 'Use HomeCloud in tests and CI: the GitHub Action, Testcontainers for Go, Python, Java and Node, or the plain binary.', 'The GitHub Action, Testcontainers, or the plain binary.'],
  ['mcp', 'AI assistants (MCP)', 'Connect Claude, Cursor, VS Code and other AI assistants to HomeCloud over MCP: setup, permissions, tools and limits.', 'Connect Claude, Cursor or VS Code, and decide what they may do.'],
  ['monitoring', 'Monitoring', 'Monitor HomeCloud with Prometheus and Grafana: the metrics it exposes, scrape configs, a dashboard and alert rules.', 'Prometheus metrics, a Grafana dashboard and alert rules.'],
  ['architecture', 'Architecture', 'How HomeCloud works inside: the request path, where state lives, what runs behind each service, and its limits.', 'What runs behind each service, and the limits.'],
  ['api', 'API reference', "HomeCloud's native REST API: every route and the IAM action that guards it, next to the AWS APIs it also speaks.", 'Every native route and the IAM action that guards it.'],
  ['comparison', 'How HomeCloud compares', 'HomeCloud next to AWS Emulator, LocalStack, moto, MinIO with k3s, OpenStack and the AWS free tier, with the trade-offs.', 'Next to emulators, OpenStack and AWS itself.'],
]
const docPaths = Object.fromEntries(docs.map(([d]) => [`docs/${d}.md`, `/docs/${d}/`]))
const docLink = (href) => {
  if (/^(https?:|mailto:|#|\/)/.test(href)) return href
  const [p, hash] = href.split('#')
  const full = join('docs', p).replace(/\/$/, '')
  if (docPaths[full]) return docPaths[full] + (hash ? `#${hash}` : '')
  if (/\.(png|webp|jpg|svg)$/.test(full)) return `https://raw.githubusercontent.com/solinode/homecloud/main/${full}`
  return `${repo}/${/\.[a-z0-9]+$/i.test(full) ? 'blob' : 'tree'}/main/${full}${hash ? `#${hash}` : ''}`
}
const changed = (f) => execFileSync('git', ['log', '-1', '--format=%cs', '--', f], { cwd: root, encoding: 'utf8' }).trim()
rmSync(join(root, 'pages/docs'), { recursive: true, force: true })
for (const [d, h1, description, cardText] of docs) {
  if (description.length > 160) throw new Error(`docs/${d}: description is ${description.length} characters`)
  const { html, toc } = markdown(read(`docs/${d}.md`).replace(/^(<!--[\s\S]*?-->\s*)?# .*\n/, '').replace(/^## Contents\n[\s\S]*?(?=^## )/m, ''), docLink)
  page({
    path: `/docs/${d}/`, title: `${h1} · HomeCloud docs`, h1, description, updated: changed(`docs/${d}.md`), eyebrow: 'Docs', lead: esc(cardText),
    trail: [['HomeCloud', '/'], ['Docs', '/docs/'], [h1, `/docs/${d}/`]],
    meta: [`<a href="${repo}/blob/main/docs/${d}.md">Edit this page on GitHub</a>`], body: html, toc,
    graph: [{ '@type': 'TechArticle', headline: h1, description, url: `${base}/docs/${d}/`, inLanguage: 'en', dateModified: changed(`docs/${d}.md`), author: org, publisher: org }],
  })
}
page({
  path: '/docs/', title: 'Documentation · HomeCloud', h1: 'Documentation', type: 'website', eyebrow: 'Docs',
  description: 'HomeCloud documentation: install it on a server, connect the AWS CLI, SDKs and Terraform, monitor it, and check what is supported.',
  lead: 'Install it, connect your tools, keep it running, and check what is supported.',
  trail: [['HomeCloud', '/'], ['Docs', '/docs/']],
  body: `<ul class="guide-grid">\n${docs.map(([d, h, , c]) => `  <li><a href="/docs/${d}/"><b>${esc(h)}</b><span>${esc(c)}</span></a></li>`).join('\n')}\n</ul>\n<p>For step-by-step setups, see the <a href="/guides/">guides</a>. The changelog, security audits and source are <a href="${repo}">on GitHub</a>.</p>`,
  graph: [{ '@type': 'CollectionPage', name: 'HomeCloud documentation', url: `${base}/docs/` }],
})

// The landing page's guide list and questions.
const between = (s, tag, body) => { const a = `<!-- ${tag} -->`, b = `<!-- /${tag} -->`; const i = s.indexOf(a), j = s.indexOf(b); if (i < 0 || j < 0) throw new Error(`pages/index.html: ${a} is missing`); return s.slice(0, i + a.length) + '\n' + body + '\n' + s.slice(j) }
const questions = JSON.parse(read('site/faq.json'))
let out = between(landing, 'guides', groups.map(([id, t]) => `    <h3 class="guide-group">${t}</h3>\n    <ul class="guide-grid reveal">\n${guides.filter((g) => g.group === id && g.home).map(card).join('\n')}\n    </ul>`).join('\n'))
out = between(out, 'faq', questions.map(([q, a]) => `      <details><summary>${esc(q)}</summary><p>${a}</p></details>`).join('\n'))
out = between(out, 'faq-ld', `<script type="application/ld+json">${JSON.stringify({ '@context': 'https://schema.org', '@type': 'FAQPage', mainEntity: questions.map(([q, a]) => ({ '@type': 'Question', name: q, acceptedAnswer: { '@type': 'Answer', text: strip(a) } })) }).replace(/</g, '\\u003c')}</script>`)
write('pages/index.html', out)

// ---- sitemap.xml and llms.txt ----

const urls = [['/', newest], ['/demo/', newest], ['/guides/', newest], ...guides.map((g) => [`/${g.slug}/`, g.updated]), ['/docs/', newest], ...docs.map(([d]) => [`/docs/${d}/`, changed(`docs/${d}.md`)])]
write('pages/sitemap.xml', `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.map(([u, d]) => `  <url><loc>${base}${u}</loc><lastmod>${d}</lastmod></url>`).join('\n')}\n</urlset>\n`)
write('pages/llms.txt', `# HomeCloud

> An open-source (AGPL-3.0), self-hosted cloud that speaks the AWS APIs. One Go binary runs about 30 AWS-compatible services on one Docker host, as real containers and VMs, with IAM enforced, a web console and persistent state. Use it as a private cloud for a homelab, research lab, campus or small team, or to build and test AWS code without an AWS account.

Limits: one Docker host, one region (us-east-1), one account, no per-user quotas, and a subset of AWS's operations. First released in September 2026. Not affiliated with Amazon.

${groups.map(([id, t]) => `## ${t}\n\n${guides.filter((g) => g.group === id).map((g) => `- [${g.h1}](${base}/${g.slug}/): ${g.card}`).join('\n')}`).join('\n\n')}

## Docs

${docs.map(([d, h, , c]) => `- [${h}](${base}/docs/${d}/): ${c}`).join('\n')}

## Source

- [GitHub](${repo})
- [Changelog](${repo}/blob/main/CHANGELOG.md)
`)
console.log(`${guides.length} guides, ${docs.length} docs pages, ${urls.length} URLs in the sitemap (v${version})`)
