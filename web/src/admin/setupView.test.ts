import { describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminSetup, AdminSetupCheck } from '../lib/types.gen'
import { partView, setupNote, setupSteps } from './setupView'

const setup = golden<AdminSetup>('admin_setup')
const check = golden<AdminSetupCheck>('admin_setup_check')
const withDone = (keys: string[]): AdminSetup => {
  const steps = setup.steps.map((s) => ({ ...s, done: keys.includes(s.key) }))
  return { steps, left: steps.filter((s) => !s.done).length, shown: true }
}

describe('первая настройка', () => {
  it('пять шагов по порядку: номер, название, что сделать и кнопка на экран шага на новом месте', () => {
    const steps = setupSteps(setup)
    expect(steps.map((s) => [s.n, s.title, s.done, s.action, s.href])).toEqual([
      [1, 'Бренд', true, 'Задать название', '#/look/miniapp'],
      [2, 'Тарифы', false, 'Открыть тарифы', '#/sales/tariffs'],
      [3, 'Касса', true, 'Открыть кассы', '#/money/gateways'],
      [4, 'Поддержка', false, 'Указать контакт', '#/settings/support.contact'],
      [5, 'Проверка бота', false, 'Проверить', ''],
    ])
    for (const s of steps) expect(s.text, s.key).toMatch(/^[А-Я].+\.$/)
  })

  it('главная кнопка только у первого несделанного шага', () => {
    expect(setupSteps(setup).map((s) => s.next)).toEqual([false, true, false, false, false])
    expect(setupSteps(withDone(['brand', 'tariffs', 'gateway', 'support'])).map((s) => s.next)).toEqual([false, false, false, false, true])
    expect(setupSteps(withDone(['brand', 'tariffs', 'gateway', 'support', 'check'])).some((s) => s.next)).toBe(false)
  })

  it('строка под заголовком: сколько сделано и сколько осталось', () => {
    expect(setupNote(setup)).toBe('Сделано 2 из 5, осталось 3 шага')
    expect(setupNote(withDone(['brand', 'tariffs', 'gateway', 'support']))).toBe('Сделано 4 из 5, остался 1 шаг')
    expect(setupNote(withDone([]))).toBe('Сделано 0 из 5, осталось 5 шагов')
    expect(setupNote(withDone(['brand', 'tariffs', 'gateway', 'support', 'check']))).toBe('Все шаги сделаны')
  })

  it('итог проверки по частям словами, у части, которая не прошла, что сделать', () => {
    expect(check.parts.map(partView)).toEqual([
      { key: 'panel', ok: false, text: 'Панель не отвечает. Проверьте, что она работает, и нажмите «Проверить» ещё раз' },
      { key: 'message', ok: true, text: 'Сообщение ушло, загляните в Telegram' },
    ])
    expect(partView({ key: 'panel', ok: true, reason: '' }).text).toBe('Панель отвечает')
    expect(partView({ key: 'message', ok: false, reason: 'not_sent' }).text).toBe(
      'Сообщение не ушло. Напишите боту /start и нажмите «Проверить» ещё раз',
    )
    expect(partView({ key: 'new_part', ok: false, reason: 'down' }).text).toBe('new_part: down')
  })
})
