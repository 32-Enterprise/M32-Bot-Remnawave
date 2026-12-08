// Собирает фронт и SDK своего дизайна и падает, если Vite что-то предупредил («известных» предупреждений не бывает)
// или в бандл попал серверный Svelte. Вывод сборки печатается как есть, проверка смотрит на него целиком.
import { spawnSync } from 'node:child_process'
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const vite = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))
const web = fileURLToPath(new URL('..', import.meta.url))

/** Запуск node-скрипта в web: вывод как есть, ненулевой выход или предупреждение роняют сборку. */
function run(args) {
  const r = spawnSync(process.execPath, args, {
    cwd: web,
    encoding: 'utf8',
    env: { ...process.env, NO_COLOR: '1' }, // без цветовых кодов строки читаются как есть
  })
  process.stdout.write(r.stdout ?? '')
  process.stderr.write(r.stderr ?? '')
  if (r.error) throw r.error
  if (r.status !== 0) process.exit(r.status ?? 1)
  // warn и warning отдельным словом, externalized от Vite и «(!)» от Rolldown о тяжёлых кусках.
  const bad = `${r.stdout}\n${r.stderr}`.split('\n').filter((line) => /\bwarn(ing)?\b|externalized|\(!\)/i.test(line))
  if (bad.length > 0) {
    console.error(`\nсборка с предупреждениями (${bad.length}):\n${bad.join('\n')}`)
    process.exit(1)
  }
}

run([vite, 'build'])
// SDK своего дизайна: модуль, обычный скрипт и типы в build/design-sdk (их отдаёт /design-sdk/).
run([vite, 'build', '--config', 'sdk/vite.config.ts'])
run([fileURLToPath(new URL('sdk-types.mjs', import.meta.url))])

// Шаблон своего дизайна (examples/design-starter) держит рядом свежий SDK: обычный скрипт без карты исходников
// и типы для редактора. Поменялся SDK: git покажет и копию в шаблоне.
const sdk = new URL('../build/design-sdk/', import.meta.url)
const starter = new URL('../../examples/design-starter/', import.meta.url)
const iife = readFileSync(new URL('worker-design.iife.js', sdk), 'utf8').replace(/\n\/\/# sourceMappingURL=\S+\s*$/, '\n')
writeFileSync(new URL('design/worker-design.iife.js', starter), iife)
writeFileSync(new URL('worker-design.d.ts', starter), readFileSync(new URL('worker-design.d.ts', sdk)))

// Серверная сборка Svelte в бандле значит, что mount бросает ошибку и страница пустая.
const assets = new URL('../build/assets/', import.meta.url)
const server = readdirSync(assets).filter(
  (f) => f.endsWith('.js') && readFileSync(new URL(f, assets), 'utf8').includes('lifecycle_function_unavailable'),
)
if (server.length > 0) {
  console.error(`в сборке серверный Svelte: ${server.join(', ')}`)
  process.exit(1)
}
