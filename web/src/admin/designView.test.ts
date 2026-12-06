import { describe, expect, it } from 'vitest'
import type { AdminDesign } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import {
  applyPreset,
  customJSON,
  customProblem,
  defaultMenu,
  itemTitle,
  lookProblem,
  looksJSON,
  menuProblem,
  moveItem,
  nextCustomID,
  parseLooks,
  parseMenu,
  photoProblem,
  presets,
  screenTitle,
} from './designView'

describe('раздел «Оформление» на эталоне API', () => {
  it('экраны с подписями, баннер первым', () => {
    const d = golden<AdminDesign>('admin_design')
    expect(d.screens[0]?.key).toBe('default')
    expect(d.screens.map((s) => screenTitle(s.key))).not.toContain('menu')
    expect(parseLooks(d.looks)['btn.buy']?.icon).toBe('5')
  })
})

describe('раскладка меню', () => {
  it('те же правила, что на сервере', () => {
    const cases: [string, string[][], string][] = [
      ['меню по умолчанию', defaultMenu, ''],
      ['без покупки', [['sub', 'con']], 'Купить'],
      ['четыре в ряду', [['sub', 'con', 'buy', 'bal']], 'до 3'],
      ['пустой ряд', [['sub', 'buy'], []], 'Пустой ряд'],
      ['повтор', [['sub', 'buy'], ['sub']], 'повторяется'],
      ['чужой пункт', [['sub', 'buy', 'nope']], 'не найден'],
      ['свой пункт 11', [['sub', 'buy', 'c:11']], 'не найден'],
      ['свои пункты', [['sub', 'buy'], ['c:1', 'c:10']], ''],
      ['пункт app', [['app', 'sub'], ['buy']], ''],
    ]
    for (const [name, rows, want] of cases) {
      const got = menuProblem(rows)
      if (want) expect(got, name).toContain(want)
      else expect(got, name).toBe('')
    }
    expect(menuProblem(Array.from({ length: 13 }, (_, i) => (i ? ['ref'] : ['sub', 'buy'])))).toContain('Рядов')
  })

  it('четвёртый пункт в полный ряд не встаёт', () => {
    const rows = [['sub', 'con', 'buy'], ['bal']]
    const res = moveItem(rows, 'bal', 0, 1)
    expect(res.hint).toBe('В ряду до 3 кнопок')
    expect(res.rows).toEqual(rows)
  })

  it('перенос между рядами убирает опустевший ряд', () => {
    const res = moveItem([['sub', 'buy'], ['ref']], 'ref', 0, 1)
    expect(res.rows).toEqual([['sub', 'ref', 'buy']])
    expect(moveItem([['sub', 'buy']], 'buy', 1, 0).rows).toEqual([['sub'], ['buy']])
  })

  it('пустая или битая настройка это меню по умолчанию', () => {
    expect(parseMenu('')).toEqual(defaultMenu)
    expect(parseMenu('[[1]]')).toEqual(defaultMenu)
    expect(parseMenu('[["sub","buy"]]')).toEqual([['sub', 'buy']])
  })
})

describe('свои пункты', () => {
  it('ссылка только https или t.me, у страницы заголовок и текст', () => {
    expect(customProblem([{ id: 1, text: 'Канал', url: 't.me/kivic' }])).toBe('')
    expect(customProblem([{ id: 1, text: 'Сайт', url: 'http://example.com' }])).toContain('https')
    expect(customProblem([{ id: 1, text: 'Правила', title: '', body: 'x' }])).toContain('заголовок')
    expect(customProblem([{ id: 1, text: 'Правила', title: 't', body: 'x'.repeat(3001) }])).toContain('3000')
    expect(customProblem([{ id: 1, text: '', url: 'https://a' }])).toContain('текст кнопки')
    expect(customProblem([{ id: 1, text: 'a', url: 'https://a' }, { id: 1, text: 'b', url: 'https://b' }])).toContain('повторяется')
  })

  it('в настройку идёт ровно одно из ссылки и страницы', () => {
    expect(customJSON([{ id: 2, text: 'Правила', url: '', title: 'Т', body: 'Б', emoji: '📜' }])).toBe(
      '[{"id":2,"text":"Правила","emoji":"📜","title":"Т","body":"Б"}]',
    )
    expect(customJSON([])).toBe('')
  })

  it('номер нового пункта первый свободный', () => {
    expect(nextCustomID([{ id: 1, text: 'a' }, { id: 3, text: 'b' }])).toBe(2)
    expect(nextCustomID(Array.from({ length: 10 }, (_, i) => ({ id: i + 1, text: 'x' })))).toBe(0)
  })

  it('подпись пункта и удалённый пункт', () => {
    const custom = [{ id: 1, text: 'Канал', emoji: '📣', url: 'https://t.me/x' }]
    expect(itemTitle('c:1', {}, custom)).toBe('📣 Канал')
    expect(itemTitle('c:2', {}, custom)).toContain('удалён')
    expect(itemTitle('buy', { buy: '🛒 Купить' }, custom)).toBe('🛒 Купить')
  })
})

describe('кнопки', () => {
  const buy = { key: 'btn.buy', text: '🛒 Купить', no_hide: false, no_icon: false }
  const back = { key: 'btn.back', text: '← Назад', no_hide: true, no_icon: false }
  const yes = { key: 'btn.yes', text: 'Да', no_hide: true, no_icon: true }

  it('проверка оформления как на сервере', () => {
    expect(lookProblem(buy, { emoji: '⭐', style: 'success' })).toBe('')
    expect(lookProblem(buy, { emoji: 'abc' })).toContain('без букв')
    expect(lookProblem(buy, { icon: '12a' })).toContain('цифр')
    expect(lookProblem(back, { hide: true })).toContain('нельзя')
    expect(lookProblem(yes, { icon: '1' })).toContain('без значков')
    expect(lookProblem(buy, { emoji: '-' })).toBe('')
  })

  it('пустое оформление не пишется, ключи по порядку', () => {
    expect(looksJSON({ 'btn.sub': { style: 'primary' }, 'btn.buy': { emoji: '', hide: false } })).toBe('{"btn.sub":{"style":"primary"}}')
    expect(looksJSON({})).toBe('')
  })

  it('набор меняет цвета и эмодзи, значки и скрытие остаются, отмена возвращает как было', () => {
    const before = { 'btn.buy': { icon: '5', style: 'danger' }, 'btn.ref': { hide: true, emoji: '👥' } }
    const bright = presets.find((p) => p.id === 'bright')!
    const after = applyPreset(before, bright.looks, ['btn.buy', 'btn.ref', 'btn.sub'])
    expect(after['btn.buy']).toEqual({ icon: '5', hide: undefined, emoji: '⚡', style: 'success' })
    expect(after['btn.ref']).toEqual({ icon: undefined, hide: true, emoji: '🤝', style: undefined })
    expect(after['btn.connect']).toBeUndefined()
    const saved = looksJSON(before)
    expect(looksJSON(parseLooks(saved))).toBe(saved)
  })
})

describe('фото экрана', () => {
  it('JPEG или PNG до 5 МБ', () => {
    expect(photoProblem({ type: 'image/png', size: 1000 })).toBe('')
    expect(photoProblem({ type: 'application/zip', size: 10 })).toContain('JPEG')
    expect(photoProblem({ type: 'image/jpeg', size: 6 * 1024 * 1024 })).toContain('5 МБ')
  })
})
