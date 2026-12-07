// Загрузка своих экранов вида отдельным куском сборки: один раз и только у этого вида. Главная зовёт заранее,
// пока абонент на ней. Не загрузилось: следующая попытка грузит заново.
import type { Component } from 'svelte'
import { match } from '../../../lib/router'
import { OWN, type OwnPattern } from './routes'

export type Screen = Component<{ params: Record<string, string> }>
export type Screens = Record<OwnPattern, Screen>

let pending: Promise<Screens> | null = null
let ready: Screens | null = null

export function loadScreens(): Promise<Screens> {
  pending ??= import('./screens').then(
    (m) => (ready = m.SCREENS),
    (e: unknown) => {
      pending = null
      throw e
    },
  )
  return pending
}

/** Экраны, если уже загружены: тогда экран рисуется сразу, без кадра ожидания. */
export function loadedScreens(): Screens | null {
  return ready
}

/** Свой экран по адресу и его параметры; null, если у адреса своего экрана нет. */
export function pick(screens: Screens, path: string): { screen: Screen; params: Record<string, string> } | null {
  for (const p of OWN) {
    const params = match(p, path)
    if (params) return { screen: screens[p], params }
  }
  return null
}
