<script lang="ts">
  // Шторка подтверждения «Кошелька»: значок в квадрате, вопрос, что будет, кнопка действия и «Отмена».
  // Опасное действие красным. Ошибка с кодом под текстом, шторка остаётся открытой.
  import type { Snippet } from 'svelte'
  import { useT } from '../../../lib/context'
  import Drawer from './Drawer.svelte'
  import type { WIcon } from './icons'
  import I from './I.svelte'

  interface Props {
    /** id заголовка внутри шторки. */
    id: string
    icon: WIcon
    /** Цвет квадрата: токен вида. */
    color: string
    title: string
    say: string
    /** Подпись кнопки действия. */
    yes: string
    danger?: boolean
    busy?: boolean
    failure?: string
    onyes: () => void
    onclose: () => void
    /** Что ещё показать под ошибкой, например «Пополнить на разницу». */
    children?: Snippet
  }
  let { id, icon, color, title, say, yes, danger = false, busy = false, failure = '', onyes, onclose, children }: Props = $props()
  const t = useT()
</script>

<Drawer labelledby={id} {onclose}>
  <span class="w-sq xl mark" style:--c={color}><I name={icon} /></span>
  <h2 class="w-title" {id}>{title}</h2>
  <p class="w-say">{say}</p>
  {#if failure}<p class="w-error fail" role="alert">{failure}</p>{/if}
  {@render children?.()}
  <div class="two">
    <button class="w-btn w-tap" class:danger class:tint={danger} type="button" disabled={busy} onclick={onyes}>{yes}</button>
    <button class="w-btn soft w-tap" type="button" onclick={onclose}>{$t('app.devices_cancel')}</button>
  </div>
</Drawer>

<style>
  .mark {
    margin: 8px auto 0;
  }
  .fail {
    margin: -8px 8px 16px;
  }
  .two {
    display: grid;
    gap: 8px;
  }
</style>
