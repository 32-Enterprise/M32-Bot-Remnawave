// slashTo ставит курсор в поле поиска по клавише «/», если курсор не стоит в другом поле.
export function slashTo(input: HTMLInputElement | undefined, e: KeyboardEvent) {
  if (!input || e.key !== '/' || e.metaKey || e.ctrlKey || e.altKey) return
  const t = e.target
  if (t instanceof HTMLElement && (t.closest('input, textarea, select') || t.isContentEditable)) return
  e.preventDefault()
  input.focus()
}
