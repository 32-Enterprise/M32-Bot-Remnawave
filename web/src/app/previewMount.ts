// Макет кабинета для раздела админки «Mini App». Админка грузит этот модуль отдельным куском, вместе с ним и видом
// приходят стили кабинета: у них свои классы и [data-style], админку они не трогают. Общие стили кабинета
// (base.css: .btn, .card, body) и корень рамки (preview.css) приходят текстом и в документ не попадают: админка
// кладёт их только в тень рамки телефона.
import { mount, unmount } from 'svelte'
import base from '../lib/base.css?inline'
import frame from './preview.css?inline'
import { previewApp, type PreviewOptions } from './preview'
import PreviewHome from './PreviewHome.svelte'
import type { Style } from './styles'

export { loadStyle } from './styles'

/** Стили рамки по порядку: корень .kab, потом основа кабинета. */
export const FRAME_CSS = [frame, base]

export interface Shown {
  /** Новое название сервиса на экране без перезапуска. */
  rename(name: string): void
  stop(): void
}

/** Рисует главную вида на примере в target (внутри .kab). */
export function showHome(target: HTMLElement, view: Style, o: PreviewOptions): Shown {
  const p = previewApp(o)
  const app = mount(PreviewHome, { target, props: { view }, context: p.context })
  return {
    rename: p.rename,
    stop: () => void unmount(app),
  }
}
