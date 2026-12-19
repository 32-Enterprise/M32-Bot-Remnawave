import { describe, expect, it, vi } from 'vitest'
import { ApiError } from './api'
import { toBase64 } from './appIconView'
import { CARD_H, CARD_W, drawCard } from './brandCards'
import { cardCaption, failNote, loadIcon, makeShots, putNote, putShots, shotBody, type Look, type Shot } from './brandShots'

// Картинки экранов бота из бренда: подпись экрана, файлы на холсте, запись по одной и итог словами. Само рисование
// карточки проверяет brandCards.test.ts: здесь drawCard записывает, что ему дали.
vi.mock('./brandCards', async (orig) => ({ ...(await orig<typeof import('./brandCards')>()), drawCard: vi.fn() }))

describe('подпись экрана на картинке', () => {
  it.each([
    ['главное меню', 'menu', 'Главное меню'],
    ['оплата', 'pay', 'Оплата'],
    ['кнопка «Открыть» без пояснения в скобках', 'app', 'Открыть приложение'],
    ['общий баннер без подписи: его видят на разных экранах', 'default', ''],
    ['свои страницы без подписи: у каждой своё название', 'page', ''],
  ])('%s', (_, key, want) => expect(cardCaption(key)).toBe(want))
})

describe('итог записи словами', () => {
  it.each([
    [6, 1, 'Поставлено 6 картинок, у 1 экрана своё фото оставлено'],
    [17, 1, 'Поставлено 17 картинок, у 1 экрана своё фото оставлено'],
    [18, 0, 'Поставлено 18 картинок'],
    [1, 0, 'Поставлена 1 картинка'],
    [2, 2, 'Поставлены 2 картинки, у 2 экранов свои фото оставлены'],
    [0, 3, 'У 3 экранов свои фото оставлены'],
    [0, 0, ''],
  ])('поставлено %i, своих оставлено %i', (done, kept, want) => expect(putNote(done, kept)).toBe(want))
})

describe('экраны без картинки словами', () => {
  const why = 'Неверные данные: Telegram не принял фото'
  it.each([
    ['один экран', ['Баланс'], `Экран «Баланс» без картинки. ${why}`],
    ['два экрана', ['Баланс', 'Оплата'], `Экраны «Баланс» и «Оплата» без картинок. ${why}`],
    ['три экрана', ['Баланс', 'Оплата', 'Язык'], `Экраны «Баланс», «Оплата» и «Язык» без картинок. ${why}`],
    ['четыре и больше числом', ['a', 'b', 'c', 'd'], `4 экрана без картинок. ${why}`],
    ['пять', ['a', 'b', 'c', 'd', 'e'], `5 экранов без картинок. ${why}`],
    ['все встали', [], ''],
  ])('%s', (_, titles, want) => expect(failNote(titles, why)).toBe(want))
})

const shot = (key: string): Shot => ({ key, caption: cardCaption(key), url: `data:image/jpeg;base64,${btoa(key)}` })

describe('запись картинок по одной', () => {
  it('тело как у ручной загрузки фото экрана: ключ экрана и файл base64', () => {
    expect(shotBody(shot('pay'))).toEqual({ screen: 'pay', data_base64: btoa('pay') })
  })

  it('по порядку; отказ на одном экране не останавливает остальные, причина словами сервера', async () => {
    const order: [string, number][] = []
    const res = await putShots([shot('menu'), shot('balance'), shot('pay')], async (s, i) => {
      order.push([s.key, i])
      if (s.key === 'balance') throw new ApiError(400, { code: 'E1002', text: 'Неверные данные', detail: 'Telegram не принял фото' })
    })
    expect(order).toEqual([
      ['menu', 0],
      ['balance', 1],
      ['pay', 2],
    ])
    expect(res).toEqual({ done: ['menu', 'pay'], failed: [{ key: 'balance', error: 'Неверные данные: Telegram не принял фото' }] })
  })
})

// Холст в happy-dom не рисует: контекст пустой, файл отдаёт подменённый toBlob.
function fakeCanvas(file: Uint8Array<ArrayBuffer>) {
  const ctx = {} as CanvasRenderingContext2D
  const canvas = { width: 0, height: 0, getContext: () => ctx, toBlob: (done: BlobCallback) => done(new Blob([file], { type: 'image/jpeg' })) }
  return { canvas, ctx }
}

describe('картинки на холсте', () => {
  const look: Look = { name: 'Север VPN', accent: '#1f6f5c', accentText: '#ffffff', icon: null }
  const JPEG = new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 1, 2, 3])

  it('на каждый экран холст 1280×640: бренд, подпись экрана и свой рисунок гильоша; файл JPEG адресом data:', async () => {
    vi.mocked(drawCard).mockClear()
    const { canvas, ctx } = fakeCanvas(JPEG)
    const shots = await makeShots(['menu', 'default', 'pay'], look, 5 << 20, canvas)
    expect([canvas.width, canvas.height]).toEqual([CARD_W, CARD_H])
    expect(vi.mocked(drawCard).mock.calls).toEqual([
      [ctx, { ...look, caption: 'Главное меню', seed: 1 }],
      [ctx, { ...look, caption: '', seed: 3 }],
      [ctx, { ...look, caption: 'Оплата', seed: 5 }],
    ])
    expect(shots.map((s) => [s.key, s.caption])).toEqual([
      ['menu', 'Главное меню'],
      ['default', ''],
      ['pay', 'Оплата'],
    ])
    expect(shots.map((s) => s.url)).toEqual(Array(3).fill(`data:image/jpeg;base64,${toBase64(JPEG)}`))
  })

  it('не уложилась в предел и при сжатии: ошибка словами, картинок нет', async () => {
    const { canvas } = fakeCanvas(JPEG)
    await expect(makeShots(['menu'], look, 3, canvas)).rejects.toThrow('Картинка тяжелее 1 КБ даже при сжатии')
  })

  it('браузер не рисует на холсте: понятная ошибка', async () => {
    const canvas = { width: 0, height: 0, getContext: () => null, toBlob: () => {} }
    await expect(makeShots(['menu'], look, 5 << 20, canvas)).rejects.toThrow('Браузер не рисует картинки, обновите страницу')
  })

  it('без адреса иконки картинка с буквой', async () => {
    expect(await loadIcon('')).toBeNull()
  })
})
