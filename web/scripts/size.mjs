// Считает вес JS и CSS кабинета и админки в gzip по манифесту сборки и падает, если больше бюджета:
// кабинет 80 КБ, админка 200 КБ. Кабинет грузит общий код точки входа и один вид (app/styles/<вид>), выбранный
// владельцем, поэтому бюджет кабинета: общий код плюс самый тяжёлый вид со своими статическими зависимостями.
// Ленивые экраны вида (его динамические импорты) грузятся позже и в бюджет не входят, их вес выводится строкой.
import { readFileSync } from 'node:fs'
import { gzipSync } from 'node:zlib'

const BUDGET = 80 * 1024
const ADMIN_BUDGET = 200 * 1024
const VIEW = /^src\/app\/styles\/([^/]+)\/index\.ts$/
const dir = new URL('../build/', import.meta.url)
const manifest = JSON.parse(readFileSync(new URL('.vite/manifest.json', dir), 'utf8'))

const chunk = (key) => {
  const c = manifest[key]
  if (!c) throw new Error(`в манифесте нет ${key}`)
  return c
}

/** Ключи манифеста: кусок и все его статические импорты. */
function keysOf(entry) {
  const seen = new Set()
  const walk = (key) => {
    if (seen.has(key)) return
    seen.add(key)
    for (const imp of chunk(key).imports ?? []) walk(imp)
  }
  walk(entry)
  return [...seen]
}

/** Файлы JS и CSS куска и всех его статических импортов. */
function closure(entry) {
  const files = keysOf(entry).flatMap((k) => [chunk(k).file, ...(chunk(k).css ?? [])])
  return new Set(files.filter((f) => /\.(js|css)$/.test(f)))
}

/** Динамические импорты вида и его кусков, кроме общего кода и того, что уже учтено (known). */
function lazyOf(entry, known) {
  const out = new Set()
  const seen = new Set()
  const walk = (key) => {
    if (seen.has(key) || common.has(chunk(key).file)) return
    seen.add(key)
    for (const imp of chunk(key).imports ?? []) walk(imp)
    for (const d of chunk(key).dynamicImports ?? []) {
      if (!known.has(chunk(d).file)) out.add(d)
      walk(d)
    }
  }
  walk(entry)
  return [...out]
}

const minus = (a, b) => new Set([...a].filter((f) => !b.has(f)))
const weigh = (files) => [...files].reduce((n, f) => n + gzipSync(readFileSync(new URL(f, dir))).length, 0)
const kb = (n) => `${(n / 1024).toFixed(1)} КБ`

// Вид грузит реестр видов (app/styles/index.ts), а он лежит в общем куске кабинета: виды это динамические
// импорты точки входа и её статических кусков.
const common = closure('app/index.html')
const views = [...new Set(keysOf('app/index.html').flatMap((k) => chunk(k).dynamicImports ?? []))].filter((k) => VIEW.test(k))
if (views.length === 0) throw new Error('у кабинета нет видов app/styles/<вид>/index.ts')

let heaviest = { name: '', size: 0 }
const lines = []
for (const key of views) {
  const name = VIEW.exec(key)[1]
  const own = minus(closure(key), common)
  const size = weigh(own)
  const known = new Set([...common, ...own])
  let lazy = new Set()
  for (const d of lazyOf(key, known)) lazy = new Set([...lazy, ...minus(closure(d), known)])
  lines.push(`  вид ${name}: ${kb(size)}, ленивые экраны ${kb(weigh(lazy))}`)
  if (size > heaviest.size) heaviest = { name, size }
}

const base = weigh(common)
const app = base + heaviest.size
const adminFiles = closure('admin/index.html')
const admin = weigh(adminFiles)
// Макет кабинета в разделе «Mini App» админка грузит лениво (app/previewMount.ts и вид), в её бюджет он не входит.
const preview = weigh(minus(closure('src/app/previewMount.ts'), adminFiles))
console.log(`кабинет: ${kb(app)} из ${kb(BUDGET)} (gzip): общий код ${kb(base)} + самый тяжёлый вид ${heaviest.name} ${kb(heaviest.size)}`)
console.log(lines.join('\n'))
console.log(`админка: ${kb(admin)} из ${kb(ADMIN_BUDGET)}, макет кабинета в «Mini App» лениво ${kb(preview)} и вид`)
if (app > BUDGET) {
  console.error(`кабинет тяжелее бюджета: ${kb(app)} > ${kb(BUDGET)}`)
  process.exit(1)
}
if (admin > ADMIN_BUDGET) {
  console.error(`админка тяжелее бюджета: ${kb(admin)} > ${kb(ADMIN_BUDGET)}`)
  process.exit(1)
}
