// Экраны вида «Свет» кроме главной: отдельный кусок сборки, грузится один раз и только у этого вида.
// Не загрузился: следующая попытка грузит заново.
import type { Component } from 'svelte'
import { match } from '../../../lib/router'
import { OWN, type OwnPattern } from './routes'

export type Screen = Component<{ params: Record<string, string> }>
export type Screens = Record<OwnPattern, Screen>

let pending: Promise<Screens> | null = null

export function loadScreens(): Promise<Screens> {
  pending ??= import('./screens').then(
    (m) => m.SCREENS,
    (e: unknown) => {
      pending = null
      throw e
    },
  )
  return pending
}

/** Экран вида по адресу: первый образец, под который подходит путь. */
export function pick(screens: Screens, path: string): Screen | null {
  const p = OWN.find((x) => match(x, path))
  return p ? screens[p] : null
}
