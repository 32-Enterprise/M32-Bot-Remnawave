// Собирает типы SDK своего дизайна одним файлом build/design-sdk/worker-design.d.ts: нужные ему типы API кабинета
// (types.gen.ts), типы моста (app/design/wire.ts) и сам SDK. Импорты между ними убираются, файл проверяется
// компилятором отдельно: разработчик дизайна кладёт его рядом с worker-design.js и больше ничего не ставит.
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

const web = fileURLToPath(new URL('..', import.meta.url))
const entry = path.join(web, 'sdk/worker-design.ts')
const out = path.join(web, 'build/design-sdk/worker-design.d.ts')
/** Части файла в порядке вывода. */
const PARTS = ['src/lib/types.gen.ts', 'src/app/design/wire.ts', 'sdk/worker-design.ts']

const base = {
  strict: true,
  target: ts.ScriptTarget.ES2022,
  module: ts.ModuleKind.ESNext,
  moduleResolution: ts.ModuleResolutionKind.Bundler,
  lib: ['lib.es2022.d.ts', 'lib.dom.d.ts', 'lib.dom.iterable.d.ts'],
  types: [],
  skipLibCheck: true,
}

function fail(what, diags) {
  const text = ts.formatDiagnostics(diags, { getCanonicalFileName: (f) => f, getCurrentDirectory: () => web, getNewLine: () => '\n' })
  console.error(`${what}:\n${text}`)
  process.exit(1)
}

const emitted = new Map()
const host = ts.createCompilerHost({ ...base, declaration: true, emitDeclarationOnly: true })
host.writeFile = (name, text) => emitted.set(path.resolve(name), text)
const program = ts.createProgram([entry], { ...base, declaration: true, emitDeclarationOnly: true }, host)
const pre = ts.getPreEmitDiagnostics(program)
if (pre.length > 0) fail('ошибки типов SDK', pre)
const res = program.emit()
if (res.emitSkipped || res.diagnostics.length > 0) fail('типы SDK не собрались', res.diagnostics)

// Импорт и реэкспорт из соседних частей: их содержимое и так в файле.
const link = /^(?:import|export)\b[^;]*?\bfrom\s*['"][^'"]+['"];?[ \t]*\n/gm
const texts = PARTS.map((p) => {
  const text = emitted.get(path.join(web, p.replace(/\.ts$/, '.d.ts')))
  if (text === undefined) {
    console.error(`нет типов для ${p}`)
    process.exit(1)
  }
  return text.replace(link, '').replace(/^export \{\};?\n/gm, '')
})

/** Имена типов, на которые ссылается текст. */
function refs(node, into = new Set()) {
  if (ts.isTypeReferenceNode(node) && ts.isIdentifier(node.typeName)) into.add(node.typeName.text)
  if (ts.isExpressionWithTypeArguments(node) && ts.isIdentifier(node.expression)) into.add(node.expression.text)
  ts.forEachChild(node, (n) => void refs(n, into))
  return into
}

// Из типов API кабинета остаются только те, до которых дотягиваются мост и SDK: типов админки в файле нет.
const api = ts.createSourceFile('api.d.ts', texts[0], ts.ScriptTarget.ES2022, true)
const decls = new Map(api.statements.filter((st) => st.name).map((st) => [st.name.text, st]))
const want = new Set()
const queue = [...texts.slice(1).flatMap((t) => [...refs(ts.createSourceFile('x.d.ts', t, ts.ScriptTarget.ES2022, true))])]
while (queue.length > 0) {
  const name = queue.pop()
  if (want.has(name) || !decls.has(name)) continue
  want.add(name)
  queue.push(...refs(decls.get(name)))
}
texts[0] = api.statements
  .filter((st) => st.name && want.has(st.name.text))
  .map((st) => st.getFullText(api).replace(/^\n+/, ''))
  .join('\n')
const parts = texts.map((t, i) => `// ${PARTS[i]}\n${t}`)
const version = /SDK_VERSION = '([^']+)'/.exec(readFileSync(entry, 'utf8'))?.[1] ?? ''
const head = `// Типы SDK своего дизайна Mini App Worker ${version}. Файл собран из исходников Worker, правки в нём не сохраняются.\n`
mkdirSync(path.dirname(out), { recursive: true })
writeFileSync(out, head + parts.join('\n'))

// Файл должен собираться сам по себе, без исходников Worker.
const check = ts.createProgram([out], { ...base, noEmit: true })
const after = ts.getPreEmitDiagnostics(check)
if (after.length > 0) fail('worker-design.d.ts не собирается сам по себе', after)
if (/^import\b/m.test(readFileSync(out, 'utf8'))) {
  console.error('в worker-design.d.ts остался импорт')
  process.exit(1)
}
console.log(`типы SDK: ${path.relative(web, out)}`)
