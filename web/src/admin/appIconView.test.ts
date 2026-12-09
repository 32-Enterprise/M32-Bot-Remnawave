import { describe, expect, it } from 'vitest'
import { iconProblem, iconStatus, maxIconBytes, toBase64 } from './appIconView'

describe('иконка кабинета', () => {
  it('статус по состоянию', () => {
    expect(iconStatus({ custom: false, updated_at: null, url: '/app/icon.png?v=default-1' })).toBe('Иконка по умолчанию')
    expect(iconStatus({ custom: true, updated_at: '2026-03-01T00:00:00Z', url: '/app/icon.png?v=1-2' })).toBe('Загружена своя иконка')
  })

  it('файл: только PNG и до 64 КБ', () => {
    expect(iconProblem({ type: 'image/png', size: 1000 })).toBe('')
    expect(iconProblem({ type: 'image/png', size: maxIconBytes })).toBe('')
    expect(iconProblem({ type: 'image/png', size: maxIconBytes + 1 })).toBe('Файл тяжелее 64 КБ')
    expect(iconProblem({ type: 'image/jpeg', size: 10 })).toBe('Нужен файл PNG')
  })

  it('base64 совпадает с эталоном, в том числе на больших файлах', () => {
    expect(toBase64(new Uint8Array([72, 101, 108, 108, 111]))).toBe('SGVsbG8=')
    const big = new Uint8Array(70000).fill(65)
    expect(atob(toBase64(big))).toHaveLength(70000)
  })
})
