<script lang="ts">
  // Шторка подтверждения: значок, вопрос, что будет, опасная кнопка и «Отмена». Удаление устройства, сброс,
  // отмена смены тарифа, новая ссылка, выход везде.
  import type { Snippet } from 'svelte'
  import { useT } from '../../../lib/context'
  import type { CardIcon } from './icons'
  import Icon from './Icon.svelte'
  import Sheet from './Sheet.svelte'

  interface Props {
    icon: CardIcon
    /** Вопрос строкой или своей разметкой (с выделенным именем). */
    title?: string
    head?: Snippet
    hint?: string
    ok: string
    busy?: boolean
    failure?: string
    onok: () => void
    onclose: () => void
  }
  let { icon, title = '', head, hint = '', ok, busy = false, failure = '', onok, onclose }: Props = $props()
  const t = useT()
</script>

<Sheet label={ok} {onclose}>
  <div class="confirm">
    <span class="big"><Icon name={icon} size={30} /></span>
    <h2 class="h">{#if head}{@render head()}{:else}{title}{/if}</h2>
    {#if hint}<p class="p">{hint}</p>{/if}
  </div>
  {#if failure}<p class="error" role="alert">{failure}</p>{/if}
  <div class="btns">
    <button class="btn danger wide" type="button" disabled={busy} onclick={onok}>{ok}</button>
    <button class="btn soft wide" type="button" onclick={onclose}>{$t('app.devices_cancel')}</button>
  </div>
</Sheet>

<style>
  .confirm {
    display: grid;
    justify-items: center;
    padding: 8px 8px 0;
    text-align: center;
  }
  .big {
    display: grid;
    place-items: center;
    width: 64px;
    height: 64px;
    margin-bottom: 16px;
    border-radius: 20px;
    background: var(--surface-2);
    --i-w: 1.6;
  }
  .h {
    font: 500 22px/28px var(--font);
    letter-spacing: -0.02em;
    text-wrap: balance;
  }
  .h :global(b) {
    font-weight: 650;
  }
  .p {
    max-width: 310px;
    margin-top: 8px;
    color: var(--hint);
    font: 400 15px/20px var(--font);
    text-wrap: balance;
  }
  .btns {
    display: grid;
    gap: 8px;
    margin-top: 24px;
  }
  .error {
    margin-top: 12px;
    color: var(--danger);
    font: 400 14px/19px var(--font);
    text-align: center;
  }
</style>
