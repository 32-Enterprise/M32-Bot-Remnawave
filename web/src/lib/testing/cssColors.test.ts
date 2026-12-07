import { describe, expect, it } from 'vitest'
import { colorProblems, okColor } from './cssColors'

const css = (body: string) => colorProblems(`.x { ${body} }`, 'css')

describe('правило цвета кабинета', () => {
  it('разрешённые цвета', () => {
    for (const c of [
      'var(--accent)',
      'var(--surface, var(--bg))',
      'white',
      'Black',
      'transparent',
      'currentColor',
      '#fff',
      '#000000',
      'rgb(255 255 255 / 0.07)',
      'rgba(0, 0, 0, .4)',
      'color-mix(in srgb, var(--accent) 20%, transparent)',
      'color-mix(in oklch, var(--accent), var(--bg) 40%)',
      'color-mix(in srgb, white 12%, color-mix(in srgb, var(--accent), black 30%))',
      'oklch(from var(--accent) 0.95 0.03 h)',
      'oklch(from var(--accent) calc(l + 0.1) c calc(h + 25) / 0.6)',
      'hsl(from var(--accent) h s calc(l - 10))',
    ]) {
      expect(okColor(c), c).toBe(true)
    }
  })

  it('свои цвета нельзя', () => {
    for (const c of [
      '#7c3aed',
      'purple',
      'rgb(124 58 237)',
      'rgba(255, 255, 255, 0.5, 1)',
      'hsl(270 80% 60%)',
      'color-mix(in oklch, var(--accent), transparent)',
      'color-mix(in srgb, var(--accent), #7c3aed)',
      'color-mix(in srgb, var(--accent))',
      'oklch(0.6 0.25 300)',
      'oklch(from var(--accent) 0.6 0.25 300)',
      'oklch(from #7c3aed l c h)',
      'rgb(from var(--accent) r g b)',
      'color(display-p3 1 0 1)',
    ]) {
      expect(okColor(c), c).toBe(false)
    }
  })

  it('градиент и тень из токенов, белого, чёрного и прозрачного проходят', () => {
    expect(css('background: linear-gradient(160deg, var(--accent), color-mix(in srgb, var(--accent), black 25%));')).toEqual([])
    expect(css('box-shadow: 0 8px 24px rgb(0 0 0 / 0.18), inset 0 1px 0 rgb(255 255 255 / 0.1);')).toEqual([])
    expect(css('background: radial-gradient(circle at 30% 20%, color-mix(in srgb, white 30%, transparent), transparent 60%);')).toEqual([])
    expect(css('background: conic-gradient(from -90deg, var(--accent) calc(var(--share) * 1turn), var(--surface-2) 0);')).toEqual([])
  })

  it('градиент и тень со своим цветом ловятся', () => {
    expect(css('background: linear-gradient(135deg, #7c3aed, var(--accent));')).toEqual(['#7c3aed'])
    expect(css('background: linear-gradient(135deg, purple, var(--accent));')).toEqual(['purple'])
    expect(css('box-shadow: 0 0 40px hsl(270 80% 60% / 0.5);')).toEqual(['hsl(270 80% 60% / 0.5)'])
    expect(css('text-shadow: 0 0 8px oklch(0.7 0.2 300);')).toEqual(['oklch(0.7 0.2 300)'])
  })

  it('имена переменных, строки и слова не цвета не мешают', () => {
    expect(css("color: var(--red); font-family: 'Tan Sans'; animation: pulse-green 1s ease-in-out; transition: color 0.2s;")).toEqual([])
  })

  it('в разметке ловятся hex, свои функции и цвет в атрибуте', () => {
    const src = '<svg><path fill="tomato" /><circle stroke="var(--accent)" style="color: navy" /></svg>\n<style>.a { color: #123456 }</style>'
    expect(colorProblems(src, 'svelte').sort()).toEqual(['#123456', 'navy', 'tomato'])
    expect(colorProblems('{#each xs as x}{/each}<a href="/x">x</a>', 'svelte')).toEqual([])
  })

  it('в коде ловятся hex и цветовые функции', () => {
    expect(colorProblems("const c = '#ab12cd'; const d = `rgb(${r} 0 0)`", 'ts')).toEqual(['#ab12cd', 'rgb(${r} 0 0)'])
    expect(colorProblems("const c = 'var(--accent)'", 'ts')).toEqual([])
  })
})
