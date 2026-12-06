// Разбор Rich-сообщения Telegram из превью «Оформления» в простое дерево для показа. Неизвестное пропадает,
// чужой формат не роняет страницу.

export type PText =
  | { kind: 'plain'; text: string }
  | { kind: 'list'; items: PText[] }
  | { kind: 'link'; url: string; inner: PText }
  | { kind: 'date'; text: string }
  | { kind: 'emoji'; alt: string }
  | { kind: 'bold' | 'italic' | 'underline' | 'strikethrough' | 'spoiler' | 'code'; inner: PText }

export type PCell = { text: PText; align: string }

export type PBlock =
  | { kind: 'p' | 'footer'; text: PText }
  | { kind: 'h'; size: number; text: PText }
  | { kind: 'hr' }
  | { kind: 'quote'; blocks: PBlock[] }
  | { kind: 'details'; summary: PText; blocks: PBlock[] }
  | { kind: 'table'; rows: PCell[][]; striped: boolean }

type Obj = Record<string, unknown>

const styled = ['bold', 'italic', 'underline', 'strikethrough', 'spoiler', 'code']

export function richText(v: unknown): PText {
  if (typeof v === 'string') return { kind: 'plain', text: v }
  if (Array.isArray(v)) return { kind: 'list', items: v.map(richText) }
  if (!v || typeof v !== 'object') return { kind: 'plain', text: '' }
  const o = v as Obj
  const type = String(o.type ?? '')
  if (type === 'url') return { kind: 'link', url: safeURL(String(o.url ?? '')), inner: richText(o.text) }
  if (type === 'date_time') return { kind: 'date', text: String(o.text ?? '') }
  if (type === 'custom_emoji') return { kind: 'emoji', alt: String(o.alternative_text ?? '') }
  if (styled.includes(type)) return { kind: type as 'bold', inner: richText(o.text) }
  return richText(o.text)
}

// safeURL оставляет только https и tg ссылки: превью не должно открывать javascript: из текста владельца.
function safeURL(u: string): string {
  return /^(https:|tg:)/i.test(u) ? u : '#'
}

export function richBlocks(list: unknown[]): PBlock[] {
  const out: PBlock[] = []
  for (const v of list ?? []) {
    if (!v || typeof v !== 'object') continue
    const o = v as Obj
    switch (o.type) {
      case 'paragraph':
        out.push({ kind: 'p', text: richText(o.text) })
        break
      case 'footer':
        out.push({ kind: 'footer', text: richText(o.text) })
        break
      case 'heading':
        out.push({ kind: 'h', size: Number(o.size) || 2, text: richText(o.text) })
        break
      case 'divider':
        out.push({ kind: 'hr' })
        break
      case 'blockquote':
        out.push({ kind: 'quote', blocks: richBlocks((o.blocks as unknown[]) ?? []) })
        break
      case 'details':
        out.push({ kind: 'details', summary: richText(o.summary), blocks: richBlocks((o.blocks as unknown[]) ?? []) })
        break
      case 'table': {
        const rows = ((o.cells as unknown[][]) ?? []).map((row) =>
          (row ?? []).map((c) => {
            const cell = (c ?? {}) as Obj
            return { text: richText(cell.text), align: String(cell.align ?? 'left') }
          }),
        )
        out.push({ kind: 'table', rows, striped: !!o.is_striped })
        break
      }
    }
  }
  return out
}

// plainText это видимый текст блока для тестов и подписей.
export function plainText(t: PText): string {
  switch (t.kind) {
    case 'plain':
    case 'date':
      return t.text
    case 'list':
      return t.items.map(plainText).join('')
    case 'emoji':
      return t.alt
    default:
      return plainText(t.inner)
  }
}
