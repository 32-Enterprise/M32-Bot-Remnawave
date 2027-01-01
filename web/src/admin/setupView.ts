import { plural } from '../lib/texts'
import type { AdminCheckPart, AdminSetup } from '../lib/types.gen'
import { place } from './menu'

// Первая настройка для экрана. Что сделано и на каком экране это делается, говорит ядро (done, screen, target),
// здесь названия шагов, что в них сделать, подписи кнопок и итог проверки словами.

export interface StepView {
  key: string
  n: number
  title: string
  text: string
  done: boolean
  action: string
  href: string // пусто у проверки бота: её кнопка работает на этом экране
  next: boolean // первый несделанный шаг: его кнопка главная
}

export interface PartView {
  key: string
  ok: boolean
  text: string
}

const STEPS: Record<string, { title: string; text: string; action: string }> = {
  brand: { title: 'Бренд', text: 'Название сервиса: его видят в Mini App, на кнопке «Открыть» и в письмах.', action: 'Задать название' },
  tariffs: { title: 'Тарифы', text: 'Хотя бы один тариф со сроком и ценой, иначе абоненту нечего купить.', action: 'Открыть тарифы' },
  gateway: {
    title: 'Касса',
    text: 'Включите кассу и заполните ключи магазина: абонент видит только кассы с ключами.',
    action: 'Открыть кассы',
  },
  support: { title: 'Поддержка', text: 'Куда уйдёт вопрос абонента: в группу уведомлений или на ваш контакт.', action: 'Указать контакт' },
  check: { title: 'Проверка бота', text: 'Бот спросит панель и пришлёт вам сообщение в Telegram.', action: 'Проверить' },
}

export function setupSteps(s: AdminSetup): StepView[] {
  const next = s.steps.findIndex((st) => !st.done)
  return s.steps.map((st, i) => {
    const words = STEPS[st.key] ?? { title: st.key, text: '', action: 'Открыть' }
    return { key: st.key, n: i + 1, ...words, done: st.done, href: st.screen ? place(st.screen, st.target) : '', next: i === next }
  })
}

/** Строка под заголовком: «Сделано 2 из 5, осталось 3 шага». */
export function setupNote(s: AdminSetup): string {
  if (s.left === 0) return 'Все шаги сделаны'
  const left = `${plural(s.left, ['остался', 'осталось', 'осталось'])} ${s.left} ${plural(s.left, ['шаг', 'шага', 'шагов'])}`
  return `Сделано ${s.steps.length - s.left} из ${s.steps.length}, ${left}`
}

const PARTS: Record<string, [ok: string, fail: string]> = {
  panel: ['Панель отвечает', 'Панель не отвечает. Проверьте, что она работает, и нажмите «Проверить» ещё раз'],
  message: ['Сообщение ушло, загляните в Telegram', 'Сообщение не ушло. Напишите боту /start и нажмите «Проверить» ещё раз'],
}

export function partView(p: AdminCheckPart): PartView {
  const words = PARTS[p.key]
  const text = words ? words[p.ok ? 0 : 1] : p.ok ? p.key : `${p.key}: ${p.reason}`
  return { key: p.key, ok: p.ok, text }
}
