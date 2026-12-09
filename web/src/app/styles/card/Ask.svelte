<script lang="ts">
  // Шторка подтверждения: вопрос крупно, что будет, опасная кнопка и «Отмена». Удаление устройства, сброс,
  // отмена смены тарифа, новая ссылка, выход везде.
  import type { Snippet } from 'svelte'
  import { useT } from '../../../lib/context'
  import Sheet from './Sheet.svelte'

  interface Props {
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
  let { title = '', head, hint = '', ok, busy = false, failure = '', onok, onclose }: Props = $props()
  const t = useT()
</script>

<Sheet label={ok} {onclose}>
  <div class="confirm">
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
    padding: 4px 4px 0;
  }
  .h {
    font: 600 22px/28px var(--font);
    letter-spacing: -0.02em;
    text-wrap: balance;
  }
  .h :global(b) {
    font-weight: 650;
  }
  .p {
    margin-top: 8px;
    color: var(--hint);
    font: 400 15px/21px var(--font);
    text-wrap: pretty;
  }
  .btns {
    display: grid;
    gap: 8px;
    margin-top: 24px;
  }
  .error {
    margin: 12px 0 0;
    color: var(--danger);
    font: 400 14px/19px var(--font);
  }
</style>
