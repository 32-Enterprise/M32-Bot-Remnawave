// Раскладка картинок README: HTML-страница шириной 1600, которую снимает тот же Chrome. Ровный фон, снимки
// со скруглением и тонкой рамкой, подписи системным шрифтом. Без теней, градиентов и нарисованных корпусов.

export const WIDTH = 1600

const colors = {
  light: { bg: '#f3f3f1', line: 'rgb(0 0 0 / 0.12)', caption: '#6b6b66' },
  dark: { bg: '#121212', line: 'rgb(255 255 255 / 0.14)', caption: '#8f8f8a' },
}

// Снимок телефона 390×844. У обрезок админки свои ширина и высота в точках CSS (w, h).
const PHONE = 844 / 390
const tall = (shot, width) => Math.round((width * shot.h) / shot.w)

const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/"/g, '&quot;')

const phone = (src, width, caption) => `<figure style="width:${width}px">
  <img class="shot phone" src="${esc(src)}" style="width:${width}px;height:${Math.round(width * PHONE)}px">
  ${caption ? `<figcaption>${esc(caption)}</figcaption>` : ''}
</figure>`

const desk = (shot, width = 1504) =>
  `<img class="shot desk" src="${esc(shot.src)}" style="width:${width}px;height:${tall(shot, width)}px">`

const row = (items, width, gap) =>
  `<div class="row" style="gap:${gap}px">${items.map((x) => phone(x.src, width, x.caption)).join('')}</div>`

// layouts: имя картинки и её разметка по снимкам. Снимок телефона это { src, caption }, админки { src, w, h }.
const layouts = {
  // Сводка админки и поверх справа снизу телефон с главной абонента: верх телефона на четверти высоты админки,
  // низ ниже админки. Телефон отделён от админки полосой фона.
  hero: ([main, mob]) => {
    const w = 1280
    const h = tall(main, w)
    const pw = 340
    const ph = Math.round(pw * PHONE)
    const top = 48 + Math.round(h / 4)
    const at = (x, y, width, height) => `position:absolute;${x};top:${y}px;width:${width}px;height:${height}px`
    return `<div style="position:relative;height:${top + ph + 48}px">
  <img class="shot desk" src="${esc(main.src)}" style="${at('left:48px', 48, w, h)}">
  <img class="shot phone cut" src="${esc(mob.src)}" style="${at('right:48px', top, pw, ph)}">
</div>`
  },
  views: (shots) => `<div class="pad">${row(shots, 352, 32)}</div>`,
  brand: (shots) => `<div class="pad">${row(shots, 400, 56)}</div>`,
  friends: (shots) => `<div class="pad">${row(shots, 400, 56)}</div>`,
  // Обрезки админки одна над другой во всю ширину.
  bot: (crops) => `<div class="pad col">${crops.map((c) => desk(c)).join('')}</div>`,
  admin: ([shot]) => `<div class="pad">${desk(shot)}</div>`,
}
layouts['admin-miniapp'] = layouts.admin

export function page(name, theme, shots) {
  const c = colors[theme]
  return `<!doctype html>
<html><head><meta charset="utf-8"><style>
  * { box-sizing: border-box; margin: 0 }
  html, body { width: ${WIDTH}px; background: ${c.bg} }
  body { font: 500 22px/1.3 -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Arial, sans-serif; color: ${c.caption} }
  .pad { padding: 48px }
  .row { display: flex; justify-content: center; align-items: flex-start }
  .col { display: flex; flex-direction: column; gap: 32px }
  .shot { display: block; border: 1px solid ${c.line} }
  .phone { border-radius: 32px }
  .desk { border-radius: 12px }
  .cut { outline: 12px solid ${c.bg} }
  figcaption { margin-top: 20px; text-align: center; letter-spacing: 0.01em }
</style></head><body>${layouts[name](shots)}</body></html>`
}

export const names = Object.keys(layouts)
