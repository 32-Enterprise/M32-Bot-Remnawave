// Счёт таблицы списка без разметки: порядок строк по колонке и границы страницы.

export interface Sort {
  col: string
  desc: boolean
}

/** Строки по порядку колонки sort.col; без сортировки или у колонки без sort порядок как пришёл. Исходный массив не меняется. */
export function sorted<T>(rows: T[], cols: { id: string; sort?: (a: T, b: T) => number }[], sort: Sort | null): T[] {
  const by = sort && cols.find((c) => c.id === sort.col)?.sort
  if (!by) return rows
  return [...rows].sort((a, b) => (sort.desc ? by(b, a) : by(a, b)))
}

/** Страница page из n строк по size: с какой строки и до какой, сколько страниц. Страница за концом прижимается к последней. */
export function pageOf(n: number, size: number, page: number): { from: number; to: number; pages: number; page: number } {
  const pages = Math.max(1, Math.ceil(n / size))
  const p = Math.min(Math.max(0, page), pages - 1)
  return { from: p * size, to: Math.min(n, (p + 1) * size), pages, page: p }
}
