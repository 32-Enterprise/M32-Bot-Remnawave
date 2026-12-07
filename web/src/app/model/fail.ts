// Текст ошибки действия для абонента: ответ сервера с кодом или «нет связи». Один на все экраны и виды.
import { ApiError } from '../../lib/api'
import type { Translate } from '../../lib/texts'
import type { View } from '../../lib/view'
import type { MeResponse } from '../../lib/types.gen'

/** Отказ сервера текстом с кодом, иначе app.offline. */
export function failText(e: unknown, t: Translate): string {
  return e instanceof ApiError ? `${e.message} (${e.code})` : t('app.offline')
}

/** Язык абонента из главной; пока она не загружена, ru. */
export function langOf(me: View<MeResponse>): string {
  return me.status === 'ready' ? me.data.lang : 'ru'
}
