import { describe, expect, it } from 'vitest'
import { plainText, richBlocks, richText } from './richView'

describe('превью Rich-сообщения', () => {
  it('блоки меню: заголовок, таблица, абзац', () => {
    const blocks = richBlocks([
      { type: 'heading', size: 2, text: '🏠 Главное меню' },
      { type: 'table', is_striped: true, cells: [[{ text: 'Подписка', align: 'left' }, { text: { type: 'bold', text: 'активна' }, align: 'left' }]] },
      { type: 'paragraph', text: ['Выберите ', { type: 'italic', text: 'действие' }] },
      { type: 'неизвестный' },
      null,
    ])
    expect(blocks.map((b) => b.kind)).toEqual(['h', 'table', 'p'])
    const t = blocks[1]
    const cell = t?.kind === 'table' && t.striped ? t.rows[0]?.[1] : undefined
    expect(cell && plainText(cell.text)).toBe('активна')
    const p = blocks[2]
    expect(p?.kind === 'p' && plainText(p.text)).toBe('Выберите действие')
  })

  it('ссылка javascript не проходит, дата и Premium-эмодзи показываются текстом', () => {
    const link = richText({ type: 'url', text: 'x', url: 'javascript:alert(1)' })
    expect(link.kind === 'link' && link.url).toBe('#')
    expect(plainText(richText({ type: 'date_time', text: '01.02.2027', unix_time: 1 }))).toBe('01.02.2027')
    expect(plainText(richText({ type: 'custom_emoji', custom_emoji_id: '5', alternative_text: '🔥' }))).toBe('🔥')
  })

  it('вложенные цитата и раскрывашка', () => {
    const b = richBlocks([{ type: 'details', summary: 'Вопрос', blocks: [{ type: 'blockquote', blocks: [{ type: 'paragraph', text: 'Ответ' }] }] }])
    const d = b[0]
    expect(d?.kind === 'details' && d.blocks[0]?.kind).toBe('quote')
  })
})
