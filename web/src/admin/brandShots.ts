import { plural } from '../lib/texts'
import { errText } from './api'
import { CARD_H, CARD_W, cardFile, drawCard, type CardInput } from './brandCards'
import { screenTitle } from './designView'

// Картинки экранов бота из бренда: на каждый экран, где можно фото, картинка карты со своей подписью и своим
// рисунком гильоша. Рисует и сжимает браузер владельца на одном холсте, ставит по экрану тот же запрос, что ручная
// загрузка фото экрана. Здесь подписи, рисование, запись по одной и итог словами; кнопки в BrandScreens.svelte.

/** Бренд на картинке: название, как его видит абонент, цвет бренда и текст на нём, иконка или null (буква). */
export type Look = Pick<CardInput, 'name' | 'accent' | 'accentText' | 'icon'>

/** Готовая картинка экрана: адрес data: годится и для показа (CSP админки), и для записи. */
export interface Shot {
  key: string
  caption: string
  url: string
}

/** Холст картинок: canvas страницы или подменённый в тестах. */
interface Canvas {
  width: number
  height: number
  getContext(id: '2d'): CanvasRenderingContext2D | null
  toBlob: HTMLCanvasElement['toBlob']
}

/** Подпись экрана на картинке: его название в админке без пояснения в скобках. Общий баннер и свои страницы без
 * подписи: баннер видят на разных экранах, у страниц свои названия. */
export function cardCaption(key: string): string {
  if (key === 'default' || key === 'page') return ''
  return screenTitle(key).replace(/\s*\(.*\)$/, '')
}

function dataUrl(file: Blob): Promise<string> {
  return new Promise((done, fail) => {
    const r = new FileReader()
    r.onload = () => done(String(r.result))
    r.onerror = () => fail(r.error)
    r.readAsDataURL(file)
  })
}

/** Рисует картинки экранов по очереди на одном холсте, каждую в файл не тяжелее max. Рисунок гильоша у экрана
 * по его месту в списке, как у карт тарифов: свой у каждого и тот же от раза к разу. Не уложилась или браузер
 * не рисует: ошибка с текстом для владельца, картинок нет. */
export async function makeShots(keys: string[], look: Look, max: number, canvas: Canvas = document.createElement('canvas')): Promise<Shot[]> {
  canvas.width = CARD_W
  canvas.height = CARD_H
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('Браузер не рисует картинки, обновите страницу')
  const out: Shot[] = []
  for (const [i, key] of keys.entries()) {
    const caption = cardCaption(key)
    drawCard(ctx, { ...look, caption, seed: 2 * i + 1 })
    out.push({ key, caption, url: await dataUrl(await cardFile(canvas, max)) })
  }
  return out
}

/** Тело записи, как у ручной загрузки фото экрана. */
export function shotBody(s: Shot): { screen: string; data_base64: string } {
  return { screen: s.key, data_base64: s.url.slice(s.url.indexOf(',') + 1) }
}

/** Ставит картинки по одной: отказ на одном экране не останавливает остальные. */
export async function putShots(shots: Shot[], send: (s: Shot, i: number) => Promise<unknown>) {
  const done: string[] = []
  const failed: { key: string; error: string }[] = []
  for (const [i, s] of shots.entries()) {
    try {
      await send(s, i)
      done.push(s.key)
    } catch (e) {
      failed.push({ key: s.key, error: errText(e) })
    }
  }
  return { done, failed }
}

/** Итог записи: «Поставлено 6 картинок, у 1 экрана своё фото оставлено». */
export function putNote(done: number, kept: number): string {
  const parts: string[] = []
  if (done) parts.push(`${plural(done, ['Поставлена', 'Поставлены', 'Поставлено'])} ${done} ${plural(done, ['картинка', 'картинки', 'картинок'])}`)
  if (kept) parts.push(`у ${kept} ${plural(kept, ['экрана', 'экранов', 'экранов'])} ${kept === 1 ? 'своё фото оставлено' : 'свои фото оставлены'}`)
  const s = parts.join(', ')
  return s.charAt(0).toUpperCase() + s.slice(1)
}

/** Экраны, куда картинка не встала, и причина первого отказа. До трёх экранов по названиям, больше числом. */
export function failNote(titles: string[], reason: string): string {
  const n = titles.length
  if (!n) return ''
  const q = titles.map((t) => `«${t}»`)
  const who =
    n === 1
      ? `Экран ${q[0]} без картинки`
      : n <= 3
        ? `Экраны ${q.slice(0, -1).join(', ')} и ${q[n - 1]} без картинок`
        : `${n} ${plural(n, ['экран', 'экрана', 'экранов'])} без картинок`
  return reason ? `${who}. ${reason}` : who
}

/** Иконка для картинки, та же, что у абонента. Не загрузилась: на картинке буква названия. */
export async function loadIcon(url: string): Promise<HTMLImageElement | null> {
  if (!url) return null
  const img = new Image()
  img.src = url
  try {
    await img.decode()
    return img
  } catch {
    return null
  }
}

/** Onest нужен холсту заранее: иначе название встанет системным шрифтом. Не загрузился: рисуем системным. */
export async function loadFonts(text: string): Promise<void> {
  try {
    await document.fonts.load('600 72px Onest', text)
  } catch {
    // системный шрифт
  }
}
