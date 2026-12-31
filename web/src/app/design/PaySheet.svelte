<script lang="ts">
  // Лист денег поверх своего дизайна: что покупается, цена от сервера, баланс и кнопка оплаты; не хватает денег,
  // выбор кассы на разницу и галка автоплатежа, как на встроенном экране пополнения; дальше ожидание платежа.
  // Логика в money.svelte.ts.
  import { useT } from '../../lib/context'
  import { date, money } from '../../lib/texts'
  import type { MeResponse } from '../../lib/types.gen'
  import { missing } from '../model/buy.svelte'
  import { autopayChoice } from '../model/topup.svelte'
  import type { MoneySheet } from './money.svelte'
  import Panel from './Panel.svelte'

  interface Props {
    sheet: MoneySheet
    lang: string
  }
  let { sheet, lang }: Props = $props()
  const t = useT()

  const TITLES = { buy: 'app.buy_title', trialPaid: 'app.trial_title', giftBuy: 'app.gift_title', topup: 'app.topup_title' } as const
  const ask = $derived(sheet.ask)
  const step = $derived(sheet.step)
  const short = $derived(sheet.price === null ? 0 : missing(sheet.price, sheet.balance))
  const title = $derived(ask ? (ask.action === 'buy' && sheet.title) || $t(TITLES[ask.action]) : '')
  const watch = $derived(sheet.watch)
  const lost = $derived(sheet.result?.status === 'failed' && watch?.payment ? watch.payment.status : '')
  const sum = (kop: number) => money($t, kop, lang)
  let m = $state<MeResponse | null>(null)
  $effect(() => sheet.me.subscribe((v) => (m = v.status === 'ready' ? v.data : null)))
  const trial = $derived(ask?.action === 'trialPaid' ? (m?.paid_trial ?? null) : null)
  const flow = $derived(sheet.topupFlow)
  // Выбор тарифа для автоплатежа: галка предлагается на шаге кассы, условия грузятся заранее.
  const pending = $derived(step.kind === 'topup' ? autopayChoice(m) : null)
  $effect(() => flow?.loadTerms(pending))
  const gate = $derived(sheet.gate)

  function payText(): string {
    if (short > 0) return $t('app.buy_topup_diff', { amount: sum(short) })
    if (ask?.action === 'giftBuy') return $t('app.gift_pay')
    if (ask?.action === 'trialPaid') return $t('app.trial_pay', { price: sum(sheet.price ?? 0) })
    return $t('app.buy_pay')
  }
</script>

{#if ask}
  <Panel label={title} onclose={() => sheet.close()}>
    <h2 class="wd-title">{title}</h2>

    {#if step.kind === 'confirm' && ask.action !== 'topup'}
      {#if trial && sheet.title}<p class="wd-note">{$t('app.trial_confirm', { days: trial.days, tariff: sheet.title })}</p>{/if}
      <dl class="wd-sum">
        {#if sheet.title && ask.action === 'giftBuy'}<dt>{$t('app.buy_title')}</dt><dd>{sheet.title}</dd>{/if}
        <dt>{$t(ask.action === 'trialPaid' ? 'app.trial_period_title' : 'app.buy_period_title')}</dt>
        <dd>{$t('app.buy_days', { days: ask.days })}</dd>
        <dt>{$t('app.buy_price')}</dt>
        <dd class="num price">{sheet.price === null ? '…' : sum(sheet.price)}</dd>
        <dt>{$t('app.buy_balance')}</dt>
        <dd class="num">{sum(sheet.balance)}</dd>
        {#if short > 0}<dt>{$t('app.buy_missing')}</dt><dd class="num">{sum(short)}</dd>{/if}
      </dl>
      {#if trial && sheet.title}<p class="wd-note">{$t('app.trial_after', { tariff: sheet.title, days: ask.days })}</p>{/if}
      {#if sheet.queuedAt}<p class="wd-note">{$t('app.buy_queued', { date: date(sheet.queuedAt, lang) })}</p>{/if}
    {:else if step.kind === 'topup'}
      <p class="wd-note">{$t('app.topup_amount')}: <b class="num">{sum(sheet.amount)}</b></p>
      {#if sheet.gateways.length > 0}
        <div class="wd-gates" role="radiogroup" aria-label={$t('app.card_pay_method')}>
          {#each sheet.gateways as g (g.name)}
            <button class="wd-gate" class:on={gate === g.name} type="button" role="radio" aria-checked={gate === g.name} disabled={!!m && !!flow?.gatewayOff(m, g.name)} onclick={() => ((sheet.gateway = g.name), (sheet.failure = ''))}>{g.title}</button>
          {/each}
        </div>
      {:else}
        <p class="wd-note">{$t('app.topup_no_gateways')}</p>
      {/if}
      {#if pending && flow}
        <label class="wd-agree">
          <input type="checkbox" bind:checked={flow.agree} disabled={flow.termsAmount === 0} />
          <span>{$t('app.autopay_label')}</span>
        </label>
        {#if flow.agree}<p class="wd-note">{flow.terms}</p>{/if}
      {/if}
    {:else if step.kind === 'manual'}
      <p class="wd-details">{step.details}</p>
    {:else if step.kind === 'wait'}
      <div class="wd-wait" role="status" aria-live="polite">
        {#if lost}
          <p>{$t('app.pay_' + lost)}</p>
        {:else if watch?.failure}
          <p>{watch.failure}</p>
        {:else if watch?.gaveUp}
          <p>{$t('app.pay_gave_up')}</p>
        {:else}
          <p>{$t('app.pay_waiting')}</p>
          <p class="wd-note">{$t(watch?.offline ? 'app.offline' : 'app.pay_waiting_hint')}</p>
        {/if}
      </div>
    {/if}

    {#if sheet.failure}<p class="wd-error" role="alert">{sheet.failure}</p>{/if}

    <div class="wd-acts">
      <button class="btn soft" type="button" disabled={sheet.busy} onclick={() => sheet.close()}>{$t(step.kind === 'wait' ? 'app.wd_close' : 'app.wd_cancel')}</button>
      {#if step.kind === 'confirm'}
        <button class="btn" type="button" disabled={sheet.price === null || sheet.busy} onclick={() => sheet.pay()}>{payText()}</button>
      {:else if step.kind === 'topup'}
        <button class="btn" type="button" disabled={!gate || sheet.busy} onclick={() => sheet.topup()}>{$t('app.buy_topup_diff', { amount: sum(sheet.amount) })}</button>
      {:else if step.kind === 'manual'}
        <button class="btn" type="button" onclick={() => sheet.check()}>{$t('app.topup_check')}</button>
      {:else if lost}
        <button class="btn" type="button" onclick={() => sheet.again()}>{$t('app.pay_again')}</button>
      {/if}
    </div>
  </Panel>
{/if}

<style>
  .wd-title {
    margin: 0;
    font-size: 20px;
    line-height: 1.3;
    font-weight: 600;
  }
  .wd-sum {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 8px 12px;
    margin: 0;
  }
  .wd-sum dt {
    color: var(--hint);
  }
  .wd-sum dd {
    margin: 0;
    text-align: right;
  }
  .wd-sum .price {
    font-weight: 600;
  }
  .wd-note {
    margin: 0;
    color: var(--hint);
    font-size: 14px;
    line-height: 1.4;
  }
  .wd-note b {
    color: var(--text);
  }
  .wd-gates {
    display: grid;
    gap: 8px;
  }
  .wd-gate {
    min-height: 48px;
    padding: 0 16px;
    border: 0;
    border-radius: 12px;
    background: var(--surface-2);
    box-shadow: inset 0 0 0 1px var(--line);
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .wd-gate.on {
    box-shadow: inset 0 0 0 2px var(--text);
  }
  .wd-gate:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .wd-agree {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 48px;
    font-size: 15px;
    line-height: 1.35;
    cursor: pointer;
  }
  .wd-agree input {
    flex: none;
    width: 22px;
    height: 22px;
    margin: 0;
    accent-color: var(--accent);
  }
  .wd-details {
    margin: 0;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .wd-wait p {
    margin: 0 0 4px;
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
