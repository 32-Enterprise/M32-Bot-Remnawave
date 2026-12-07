// Что модели экранов берут у кабинета: вызовы API, роутер, главная, Telegram и тексты для ошибок.
import type { Readable } from 'svelte/store'
import type { Translate } from '../../lib/texts'
import type { AppCtx } from '../context'

export type ModelDeps = Pick<AppCtx, 'ep' | 'router' | 'me' | 'tg' | 'win'> & { t: Readable<Translate> }
