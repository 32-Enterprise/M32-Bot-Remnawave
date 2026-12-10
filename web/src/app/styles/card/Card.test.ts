import { describe, expect, it } from 'vitest'
import card from './Card.svelte?raw'
import ref from './Ref.svelte?raw'

// Вёрстку happy-dom не раскладывает: правило держит текст стилей, вид проверяется снимком витрины.
describe('карта «Карты»', () => {
  it('длинная строка не раздвигает карту: колонка не шире карты, ссылка приглашения режется многоточием', () => {
    expect(card).toMatch(/\.cin\s*{[^}]*grid-template-columns:\s*minmax\(0, 1fr\);/)
    expect(ref).toMatch(/\.url\s*{\s*overflow:\s*hidden;\s*white-space:\s*nowrap;\s*text-overflow:\s*ellipsis;/)
  })
})
