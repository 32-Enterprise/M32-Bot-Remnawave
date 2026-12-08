// Сценарии снимков админки: выражения, которые shots.mjs выполняет на странице перед снимком. Обещание 'нет' значит,
// что нужного на странице не нашлось.

// Поиск по всей админке: окно открывается клавишами ⌘K, запрос набирается в поле.
export const searchRun = (q) => `(async () => {
  dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true }))
  await new Promise((r) => setTimeout(r, 50))
  const input = document.querySelector('.cmdk input')
  if (!input) return 'нет'
  input.value = ${JSON.stringify(q)}
  input.dispatchEvent(new Event('input', { bubbles: true }))
  return 'ok'
})()`

// Mini App: выбрать вид в строке «Вид» (без сохранения) и дождаться его главной в телефоне. Кусок вида грузится
// отдельно, главная въезжает до 0,7 секунды. Функция выполняется на странице.
const pick = `async (title, style) => {
  const opt = [...document.querySelectorAll('.opt')].find((l) => l.querySelector('b')?.textContent === title)
  if (!opt) return 'нет'
  opt.querySelector('input').click()
  for (let i = 0; i < 100; i++) {
    const kab = document.querySelector('.kab-host')?.shadowRoot?.querySelector('.kab')
    if (kab?.dataset.style === style && kab.querySelector('.home')) {
      await new Promise((r) => setTimeout(r, 900))
      return 'ok'
    }
    await new Promise((r) => setTimeout(r, 50))
  }
  return 'нет'
}`
export const pickStyle = (title, style) => `(${pick})(${JSON.stringify(title)}, ${JSON.stringify(style)})`

// Mini App: выбрать «Свой» (без сохранения) и дождаться, пока дизайн в телефоне позовёт ready: фрейм виден.
// Дизайн не ответил: «Карта» на телефоне (кабинет в тени .kab-host), снимок тоже нужен. Хост ждёт дизайн до 15 секунд.
// Пауза после щелчка: телефон прежнего вида успевает смениться.
export const pickCustom = `(async () => {
  const opt = [...document.querySelectorAll('.opt')].find((l) => l.querySelector('b')?.textContent === 'Свой')
  if (!opt) return 'нет'
  opt.querySelector('input').click()
  await new Promise((r) => setTimeout(r, 200))
  for (let i = 0; i < 500; i++) {
    const kab = document.querySelector('.stage .kab-host')?.shadowRoot?.querySelector('.kab .home')
    if (document.querySelector('.stage iframe.shown') || kab) {
      await new Promise((r) => setTimeout(r, 900))
      return 'ok'
    }
    await new Promise((r) => setTimeout(r, 50))
  }
  return 'нет'
})()`

// Утечка стилей кабинета в админку: в Mini App показать все три вида, потом без перезагрузки страницы уйти на экран.
// Снимок сверяется со снимком того же экрана без захода в Mini App.
export const afterStyles = (screen) => `(async () => {
  const pick = ${pick}
  for (const [title, style] of [['Кошелёк', 'wallet'], ['Свет', 'aura'], ['Карта', 'card']]) {
    if ((await pick(title, style)) !== 'ok') return 'нет'
  }
  location.hash = '#/${screen}'
  await new Promise((r) => setTimeout(r, 300))
  return 'ok'
})()`
