import { describe, expect, it } from 'vitest'
import { repeatKey } from './repeatKey'

describe('repeatKey', () => {
  const counter = () => {
    let n = 0
    return () => `key-${++n}`
  }

  it('повтор того же запроса до ответа сервера несёт тот же ключ', () => {
    const k = repeatKey(counter())
    const body = { amount: 10000, comment: 'компенсация' }
    expect(k.for('balance', body)).toBe('key-1')
    expect(k.for('balance', { ...body })).toBe('key-1')
  })

  it('другая сумма или другое действие это новый ключ: повтор не выдаёт себя за изменённый запрос', () => {
    const k = repeatKey(counter())
    expect(k.for('balance', { amount: 10000, comment: 'x' })).toBe('key-1')
    expect(k.for('balance', { amount: 20000, comment: 'x' })).toBe('key-2')
    expect(k.for('days', { days: 30 })).toBe('key-3')
  })

  it('после ответа сервера следующее нажатие это новое действие', () => {
    const k = repeatKey(counter())
    expect(k.for('days', { days: 30 })).toBe('key-1')
    k.done('days', { days: 30 })
    expect(k.for('days', { days: 30 })).toBe('key-2')
  })

  it('другое действие между обрывом и повтором не теряет ключ первого', () => {
    const k = repeatKey(counter())
    expect(k.for('balance', { amount: 100, comment: 'x' })).toBe('key-1')
    expect(k.for('days', { days: 30 })).toBe('key-2')
    k.done('days', { days: 30 })
    expect(k.for('balance', { amount: 100, comment: 'x' })).toBe('key-1')
  })

  it('по умолчанию ключ в формате сервера', () => {
    expect(repeatKey().for('days', { days: 7 })).toMatch(/^[A-Za-z0-9_-]{16,64}$/)
  })
})
