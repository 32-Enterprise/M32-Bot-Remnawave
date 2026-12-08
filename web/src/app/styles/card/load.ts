// Экраны вида, кроме главной, лежат отдельным куском сборки: главная открывается быстрее, кусок грузится один раз
// (главная подгружает его заранее). Не загрузился: следующая попытка начнёт заново.
import type * as All from './screens'

export type Screens = typeof All
export type ScreenName = keyof Screens

let chunk: Promise<Screens> | null = null

export function loadScreens(): Promise<Screens> {
  chunk ??= import('./screens').catch((e: unknown) => {
    chunk = null
    throw e
  })
  return chunk
}
