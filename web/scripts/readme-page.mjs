// Выражения, которые readme-shots.mjs выполняет на странице в Chrome: ожидание, нажатия, чистка снимка и иконки
// брендов. Обещание 'нет' значит, что нужного на странице не нашлось.

// Страница загружена: нет заглушек загрузки (общий скелет, скелеты видов и списков админки).
export const NOT_BUSY = `!document.querySelector('[aria-busy="true"], .skeleton, .w-sk, .sk')`

// Ссылка подписки витрины ведёт на фейковую панель на 127.0.0.1 с портом: на картинке пример адреса.
export const TIDY = `(() => {
  const walk = (root) => {
    const it = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
    for (let n = it.nextNode(); n; n = it.nextNode()) {
      n.nodeValue = n.nodeValue.replace(/127\\.0\\.0\\.1:\\d+/g, 'sub.example.com')
    }
    root.querySelectorAll('*').forEach((e) => e.shadowRoot && walk(e.shadowRoot))
  }
  walk(document.body)
})()`

// Нижний край обрезки не ниже max, который не режет текст, картинку, поле или кнопку в полосе от left до right:
// снизу вверх первая строка точек, у которой до ближайшего такого элемента не меньше 4 точек. Заголовок в нижних
// 160 точках остался бы без своего содержимого: край тогда выше заголовка.
export const cleanEdge = (max, left, right) => `(() => {
  const inBand = (r) => r.height > 0 && r.right > ${left} && r.left < ${right}
  const heads = [...document.querySelectorAll('h1, h2, h3, h4')].map((h) => h.getBoundingClientRect())
    .filter((r) => inBand(r) && r.top > ${max - 160} && r.top < ${max})
  const top = Math.floor(Math.min(${max}, ...heads.map((r) => r.top - 12)))
  const boxes = []
  const add = (r) => inBand(r) && r.bottom > top - 200 && r.top < top && boxes.push([r.top - 4, r.bottom + 4])
  const walk = (root) => {
    const it = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
    for (let n = it.nextNode(); n; n = it.nextNode()) {
      if (!n.nodeValue.trim()) continue
      const range = document.createRange()
      range.selectNodeContents(n)
      for (const r of range.getClientRects()) add(r)
    }
    root.querySelectorAll('img, svg, input, textarea, select, button').forEach((e) => add(e.getBoundingClientRect()))
    root.querySelectorAll('*').forEach((e) => e.shadowRoot && walk(e.shadowRoot))
  }
  walk(document.body)
  for (let y = top; y > top - 200; y--) if (!boxes.some(([a, b]) => a < y && y < b)) return y
  return top
})()`

// Прокрутить страницу так, чтобы первый элемент selector стоял в 16 точках от верха окна.
export const scrollTo = (selector) => `(async () => {
  const el = document.querySelector(${JSON.stringify(selector)})
  if (!el) return 'нет'
  scrollBy(0, el.getBoundingClientRect().top - 16)
  await new Promise((r) => setTimeout(r, 100))
  return 'ok'
})()`

// Лист поверх страницы: прокрутить страницу под ним так, чтобы верхний край листа не резал строку текста.
export const clearEdge = (selector) => `(async () => {
  const sheet = document.querySelector(${JSON.stringify(selector)})
  if (!sheet) return 'нет'
  const top = sheet.getBoundingClientRect().top
  let cut = 0
  const it = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  for (let n = it.nextNode(); n; n = it.nextNode()) {
    if (!n.nodeValue.trim() || sheet.contains(n)) continue
    const range = document.createRange()
    range.selectNodeContents(n)
    for (const r of range.getClientRects()) {
      if (r.top < top && r.bottom > top - 8) cut = Math.max(cut, r.bottom - top + 8)
    }
  }
  document.scrollingElement.scrollBy(0, cut)
  await new Promise((r) => setTimeout(r, 100))
  return 'ok'
})()`

// Кнопка с текстом: нажать.
export const click = (text) => `(() => {
  const b = [...document.querySelectorAll('button')].find((x) => x.textContent.trim() === ${JSON.stringify(text)})
  if (!b) return 'нет'
  b.click()
  return 'ok'
})()`

// Поле: дождаться и вписать значение, как с клавиатуры.
export const fill = (selector, value) => `(async () => {
  const find = () => document.querySelector(${JSON.stringify(selector)})
  for (let i = 0; i < 30 && !find(); i++) await new Promise((r) => setTimeout(r, 100))
  const el = find()
  if (!el) return 'нет'
  el.value = ${JSON.stringify(value)}
  el.dispatchEvent(new Event('input', { bubbles: true }))
  return 'ok'
})()`

// Файл в поле выбора файла, как будто его выбрали руками: PNG из base64. Ждёт текст done, им экран говорит, что
// файл принят.
export const upload = (selector, base64, done) => `(async () => {
  const input = document.querySelector(${JSON.stringify(selector)})
  if (!input) return 'нет'
  const bytes = Uint8Array.from(atob(${JSON.stringify(base64)}), (c) => c.charCodeAt(0))
  const files = new DataTransfer()
  files.items.add(new File([bytes], 'avatar.png', { type: 'image/png' }))
  input.files = files.files
  input.dispatchEvent(new Event('change', { bubbles: true }))
  for (let i = 0; i < 50; i++) {
    if (document.body.textContent.includes(${JSON.stringify(done)})) return 'ok'
    await new Promise((r) => setTimeout(r, 100))
  }
  return 'нет'
})()`

// Иконки брендов картинки brand: простые геометрические знаки белым на цвете бренда, PNG 512×512 в base64,
// нарисованные на canvas.
const draw = (color, body) => `(() => {
  const c = document.createElement('canvas')
  c.width = c.height = 512
  const g = c.getContext('2d')
  g.fillStyle = ${JSON.stringify(color)}
  g.fillRect(0, 0, 512, 512)
  const poly = (alpha, ...pts) => {
    g.fillStyle = 'rgba(255, 255, 255, ' + alpha + ')'
    g.beginPath()
    pts.forEach(([x, y], i) => (i ? g.lineTo(x, y) : g.moveTo(x, y)))
    g.closePath()
    g.fill()
  }
  ${body}
  return c.toDataURL('image/png').split(',')[1]
})()`

export const icons = {
  // Стрелка компаса: верхняя половина ромба белая, нижняя приглушена.
  needle: (color) => draw(color, `
  poly(1, [256, 84], [340, 256], [172, 256])
  poly(0.45, [172, 256], [340, 256], [256, 428])`),
  // Два яруса треугольников один над другим.
  pine: (color) => draw(color, `
  poly(1, [256, 92], [366, 252], [146, 252])
  poly(0.6, [256, 196], [398, 412], [114, 412])`),
  // Куб в изометрии: три грани разной яркости.
  cube: (color) => draw(color, `
  poly(1, [256, 92], [398, 174], [256, 256], [114, 174])
  poly(0.62, [114, 174], [256, 256], [256, 420], [114, 338])
  poly(0.34, [256, 256], [398, 174], [398, 338], [256, 420])`),
}
