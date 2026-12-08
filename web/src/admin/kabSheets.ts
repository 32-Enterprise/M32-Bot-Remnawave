// Стили кабинета для рамки телефона в разделе «Mini App». Кабинет рисуется в тени (shadow DOM): стили админки
// туда не проходят, а стили кабинета не трогают админку. Всё, что пришло в документ, пока грузились куски кабинета
// (вид и его части), это стили кабинета; их копии кладутся в тень. Корень кабинета там обёртка .kab: правила
// для :root, html и body переписываются на неё.

/** Стили документа, пришедшие с кусками кабинета. Живут до перезагрузки страницы, как и сами куски. */
const kabinet = new Set<CSSStyleSheet>()
const copies = new WeakMap<CSSStyleSheet, CSSStyleSheet>()
const texts = new Map<string, CSSStyleSheet>()

/** Грузит кусок кабинета и запоминает стили, которые он добавил в документ. */
export async function withSheets<T>(doc: Document, load: () => Promise<T>): Promise<T> {
  const before = new Set([...doc.styleSheets])
  const out = await load()
  for (const s of doc.styleSheets) if (!before.has(s)) kabinet.add(s)
  return out
}

/** Правила корня страницы кабинета на обёртку .kab: :root, html и body в тени не находятся. */
export function frameCss(css: string): string {
  return css
    .replace(/:root\b/g, '.kab')
    .replace(/(^|[\s,{}>+~(])(?:html|body)(?=[\s,.:[{>+~)])/g, '$1.kab')
    .replace(/\.kab((?:\[[^\]]*\]|[.:][\w-]+)*)\s+\.kab(?![\w-])/g, '.kab$1')
}

function sheet(css: string): CSSStyleSheet {
  const s = new CSSStyleSheet()
  s.replaceSync(frameCss(css))
  return s
}

function textOf(s: CSSStyleSheet): string {
  try {
    return [...s.cssRules].map((r) => r.cssText).join('\n')
  } catch {
    return '' // чужой стиль без доступа к правилам: у кабинета таких нет
  }
}

/** Стили тени: свои тексты рамки по порядку, потом стили кабинета в порядке документа. */
export function frameSheets(doc: Document, own: string[]): CSSStyleSheet[] {
  const fixed = own.map((css) => texts.get(css) ?? texts.set(css, sheet(css)).get(css)!)
  const kab = [...doc.styleSheets]
    .filter((s) => kabinet.has(s))
    .map((s) => copies.get(s) ?? (copies.set(s, sheet(textOf(s))), copies.get(s)!))
  return [...fixed, ...kab]
}
