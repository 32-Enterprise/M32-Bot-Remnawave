import { describe, expect, it } from 'vitest'
import type { AdminDesign, AdminDesignPreview } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import * as view from './designView'
import {
  applyPreset,
  buttonKeys,
  customJSON,
  itemTitle,
  looksJSON,
  menuKeys,
  moveItem,
  nextCustomID,
  parseLooks,
  parseMenu,
  photoProblem,
  presets,
  problemsOf,
  resetMenuItems,
  saveItems,
  screenTitle,
} from './designView'

const design = golden<AdminDesign>('admin_design')

describe('раздел «Оформление» на эталоне API', () => {
  it('экраны с подписями, баннер первым', () => {
    expect(design.screens[0]?.key).toBe('default')
    expect(design.screens.map((s) => screenTitle(s.key))).not.toContain('menu')
    expect(parseLooks(design.looks)['btn.buy']?.icon).toBe('5')
  })

  it('пределы и меню по умолчанию приходят с сервера', () => {
    expect(design.limits.menu_in_row).toBeGreaterThan(0)
    expect(design.limits.photo_bytes).toBeGreaterThan(0)
    expect(design.default_menu.length).toBeGreaterThan(0)
  })

  it('у фронта нет своей копии правил', () => {
    for (const name of ['menuProblem', 'customProblem', 'lookProblem', 'builtinItems', 'defaultMenu', 'maxRows', 'maxInRow', 'maxCustom', 'maxPhotoBytes']) {
      expect(view, name).not.toHaveProperty(name)
    }
  })
})

describe('проблемы черновика с сервера', () => {
  it('каждая проблема попадает на свою вкладку', () => {
    const p = golden<AdminDesignPreview>('admin_design_preview_problems').problems
    expect(p.length).toBeGreaterThan(0)
    const features = design.features.map((f) => f.key)
    expect(problemsOf(p, features).map((x) => x.key)).toContain('feature.app')
    expect(problemsOf(p, menuKeys)).toEqual([])
    expect(problemsOf([{ key: 'bot.custom', code: 'E1001', text: 'x' }], menuKeys)).toHaveLength(1)
    expect(problemsOf([{ key: 'bot.buttons', code: 'E1001', text: 'x' }], buttonKeys)).toHaveLength(1)
  })
})

describe('раскладка меню', () => {
  const defaults = design.default_menu
  const inRow = design.limits.menu_in_row

  it('пустая или битая настройка это меню по умолчанию с сервера', () => {
    expect(parseMenu('', defaults)).toEqual(defaults)
    expect(parseMenu('[[1]]', defaults)).toEqual(defaults)
    expect(parseMenu('[["sub","buy"]]', defaults)).toEqual([['sub', 'buy']])
    const copy = parseMenu('', defaults)
    copy[0]!.push('x')
    expect(defaults[0]).not.toContain('x')
  })

  it('лишний пункт в полный ряд не встаёт, предел из ответа', () => {
    const rows = [['sub', 'con', 'buy'], ['bal']]
    const res = moveItem(rows, 'bal', 0, 1, 3)
    expect(res.hint).toBe('В ряду до 3 кнопок')
    expect(res.rows).toEqual(rows)
    expect(moveItem([['sub', 'buy'], ['bal']], 'bal', 0, 1, 2).hint).toBe('В ряду до 2 кнопок')
    expect(moveItem([['sub', 'buy'], ['bal']], 'bal', 0, 1, inRow + 1).hint).toBe('')
  })

  it('перенос между рядами убирает опустевший ряд', () => {
    const res = moveItem([['sub', 'buy'], ['ref']], 'ref', 0, 1, 3)
    expect(res.rows).toEqual([['sub', 'ref', 'buy']])
    expect(moveItem([['sub', 'buy']], 'buy', 1, 0, 3).rows).toEqual([['sub'], ['buy']])
  })

  it('«Меню» пишет обе настройки одной правкой, «по умолчанию» сбрасывает обе', () => {
    expect(saveItems({ 'bot.menu': '[["sub","buy"]]', 'bot.custom': undefined })).toEqual([{ key: 'bot.menu', value: '[["sub","buy"]]' }])
    expect(saveItems({ 'bot.menu': '[]', 'bot.custom': '' })).toHaveLength(2)
    expect(resetMenuItems()).toEqual([
      { key: 'bot.menu', value: '' },
      { key: 'bot.custom', value: '' },
    ])
  })
})

describe('свои пункты', () => {
  it('в настройку идёт ровно одно из ссылки и страницы', () => {
    expect(customJSON([{ id: 2, text: 'Правила', url: '', title: 'Т', body: 'Б', emoji: '📜' }])).toBe(
      '[{"id":2,"text":"Правила","emoji":"📜","title":"Т","body":"Б"}]',
    )
    expect(customJSON([])).toBe('')
  })

  it('номер нового пункта первый свободный в пределе с сервера', () => {
    expect(nextCustomID([{ id: 1, text: 'a' }, { id: 3, text: 'b' }], 10)).toBe(2)
    expect(nextCustomID(Array.from({ length: 10 }, (_, i) => ({ id: i + 1, text: 'x' })), 10)).toBe(0)
    expect(nextCustomID([{ id: 1, text: 'a' }], 1)).toBe(0)
  })

  it('подпись пункта и удалённый пункт', () => {
    const custom = [{ id: 1, text: 'Канал', emoji: '📣', url: 'https://t.me/x' }]
    expect(itemTitle('c:1', {}, custom)).toBe('📣 Канал')
    expect(itemTitle('c:2', {}, custom)).toContain('удалён')
    expect(itemTitle('buy', { buy: '🛒 Купить' }, custom)).toBe('🛒 Купить')
  })
})

describe('кнопки', () => {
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
  it('JPEG или PNG не тяжелее предела с сервера', () => {
    const max = design.limits.photo_bytes
    expect(photoProblem({ type: 'image/png', size: 1000 }, max)).toBe('')
    expect(photoProblem({ type: 'application/zip', size: 10 }, max)).toContain('JPEG')
    expect(photoProblem({ type: 'image/jpeg', size: max + 1 }, max)).toContain('5.0 МБ')
  })
})
