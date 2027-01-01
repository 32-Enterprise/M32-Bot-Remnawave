// Раскладка картинок README: прозрачная страница шириной 830, столько же занимает картинка на GitHub, поэтому
// текст на снимке читается без увеличения. Снимки со скруглением и тонкой линией по краю, без подложки, теней
// и нарисованных корпусов. Экран телефона длиннее снимка и внизу сходит на нет.

export const WIDTH = 830

const lines = { light: 'rgb(0 0 0 / 0.13)', dark: 'rgb(255 255 255 / 0.17)' }

const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/"/g, '&quot;')

// Снимок { src, w, h } шириной width точек, высота по его сторонам.
const shot = (x, width, cls = '') =>
  `<span class="shot ${cls}" style="width:${width}px;height:${Math.round((width * x.h) / x.w)}px"><img src="${esc(x.src)}"></span>`

const row = (items, gap, cls) => {
  const width = Math.floor((WIDTH - gap * (items.length - 1)) / items.length)
  return `<div class="row" style="gap:${gap}px">${items.map((x) => shot(x, width, cls)).join('')}</div>`
}

// layouts: имя картинки и её разметка по снимкам.
const one = ([x]) => shot(x, WIDTH)
const layouts = {
  hero: one,
  cabinet: (shots) => row(shots, 22, 'phone'),
  brand: (shots) => row(shots, 16, 'plate'),
  path: (shots) => row(shots, 22, 'phone'),
  bot: one,
  subscriber: one,
  setup: one,
}

export function page(name, theme, shots) {
  return `<!doctype html>
<html><head><meta charset="utf-8"><style>
  * { box-sizing: border-box; margin: 0 }
  html, body { width: ${WIDTH}px; background: transparent }
  .row { display: flex; align-items: flex-start; justify-content: space-between }
  .shot { position: relative; display: block; overflow: hidden; border-radius: 10px }
  .shot img { display: block; width: 100%; height: 100% }
  .shot::after { content: ''; position: absolute; inset: 0; border-radius: inherit; box-shadow: inset 0 0 0 1px ${lines[theme]} }
  .phone { border-radius: 20px 20px 0 0; mask-image: linear-gradient(#000 82%, transparent) }
  .plate { border-radius: 16px }
  .plate::after { content: none }
</style></head><body>${layouts[name](shots)}</body></html>`
}

export const names = Object.keys(layouts)
