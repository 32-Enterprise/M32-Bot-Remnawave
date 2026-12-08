// Подстановки в текстах: {имя} и число со словом в нужной форме. Без зависимостей: их берёт и SDK своего дизайна.
export type Vars = Record<string, string | number>
export type Translate = (key: string, vars?: Vars) => string

/** Форма слова после числа, то же правило, что texts.Plural на сервере: три формы для русского
 * («1 день, 2 дня, 5 дней»), две для английского («1 day, 2 days»), одна не меняется. */
export function plural(n: number, forms: string[]): string {
  const a = Math.abs(n)
  let i = 0
  if (forms.length === 2) i = a === 1 ? 0 : 1
  else if (forms.length >= 3) {
    const d = a % 10
    const dd = a % 100
    i = d === 1 && dd !== 11 ? 0 : d >= 2 && d <= 4 && (dd < 12 || dd > 14) ? 1 : 2
  }
  return forms[i] ?? ''
}

/** Подставляет {имя} и {имя|форма|форма|форма} (число со словом в нужной форме) в шаблон. Подстановка,
 * которой нет в vars, остаётся как есть. */
export function format(template: string, vars?: Vars): string {
  if (!vars) return template
  return template.replace(/\{([A-Za-z0-9_]+)((?:\|[^{}|]*)*)\}/g, (whole, name: string, rest: string) => {
    if (!(name in vars)) return whole
    const v = String(vars[name])
    if (!rest) return v
    const forms = rest.slice(1).split('|')
    const n = Number(v)
    return `${v} ${Number.isInteger(n) ? plural(n, forms) : (forms[forms.length - 1] ?? '')}`
  })
}
