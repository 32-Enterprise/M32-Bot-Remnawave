// Собирает фронт и падает, если Vite что-то предупредил («известных» предупреждений не бывает) или в бандл
// попал серверный Svelte. Вывод сборки печатается как есть, проверка смотрит на него целиком.
import { spawnSync } from 'node:child_process'
import { readdirSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const vite = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))
const run = spawnSync(process.execPath, [vite, 'build'], {
  cwd: fileURLToPath(new URL('..', import.meta.url)),
  encoding: 'utf8',
  env: { ...process.env, NO_COLOR: '1' }, // без цветовых кодов строки читаются как есть
})
process.stdout.write(run.stdout ?? '')
process.stderr.write(run.stderr ?? '')
if (run.error) throw run.error
if (run.status !== 0) process.exit(run.status ?? 1)

// warn и warning отдельным словом, externalized от Vite и «(!)» от Rolldown о тяжёлых кусках.
const bad = `${run.stdout}\n${run.stderr}`.split('\n').filter((line) => /\bwarn(ing)?\b|externalized|\(!\)/i.test(line))
if (bad.length > 0) {
  console.error(`\nсборка с предупреждениями (${bad.length}):\n${bad.join('\n')}`)
  process.exit(1)
}

// Серверная сборка Svelte в бандле значит, что mount бросает ошибку и страница пустая.
const assets = new URL('../build/assets/', import.meta.url)
const server = readdirSync(assets).filter(
  (f) => f.endsWith('.js') && readFileSync(new URL(f, assets), 'utf8').includes('lifecycle_function_unavailable'),
)
if (server.length > 0) {
  console.error(`в сборке серверный Svelte: ${server.join(', ')}`)
  process.exit(1)
}
