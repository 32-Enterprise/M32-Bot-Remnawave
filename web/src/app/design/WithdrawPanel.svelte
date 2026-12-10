<script lang="ts">
  // Лист Worker поверх своего дизайна для заявки на вывод: «Вывести N на •••• 1234?», что будет с деньгами,
  // «Отмена» и «Вывести». Логика в withdraw.svelte.ts.
  import { useT } from '../../lib/context'
  import { money } from '../../lib/texts'
  import { maskDetails } from '../model/withdraw.svelte'
  import Panel from './Panel.svelte'
  import type { WithdrawSheet } from './withdraw.svelte'

  interface Props {
    sheet: WithdrawSheet
    lang: string
  }
  let { sheet, lang }: Props = $props()
  const t = useT()
  const ask = $derived(sheet.ask)
</script>

{#if ask}
  <Panel label={$t('app.withdraw_title')} onclose={() => sheet.close()}>
    <h2 class="wd-title">{$t('app.wd_withdraw_ask', { amount: money($t, ask.amount, lang), details: maskDetails(ask.details) })}</h2>
    <p class="wd-note">{$t('app.withdraw_check_hint')}</p>
    {#if sheet.failure}<p class="wd-error" role="alert">{sheet.failure}</p>{/if}
    <div class="wd-acts">
      <button class="btn soft" type="button" disabled={sheet.busy} onclick={() => sheet.close()}>{$t('app.wd_cancel')}</button>
      <button class="btn" type="button" disabled={sheet.busy} onclick={() => sheet.confirm()}>{$t('app.withdraw_btn')}</button>
    </div>
  </Panel>
{/if}

<style>
  .wd-title {
    margin: 0;
    font-size: 20px;
    line-height: 1.3;
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  .wd-note {
    margin: 0;
    color: var(--hint);
    font-size: 14px;
    line-height: 1.4;
  }
  .wd-error {
    margin: 0;
    color: var(--danger);
    font-size: 14px;
  }
  .wd-acts {
    display: flex;
    gap: 8px;
  }
  .wd-acts .btn {
    flex: 1;
  }
</style>
