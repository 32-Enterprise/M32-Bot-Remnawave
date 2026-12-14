<script lang="ts">
  // Вывод денег за друзей «Кошелька» группой строк: сколько можно вывести, что станет доступно позже (бонусы
  // на удержании), открытая заявка с «Отменить заявку»
  // или «Вывести», короткая история. Шторка: сумма и реквизиты, потом проверка заявки. Логика
  // в model/withdraw.svelte.ts, решает всё сервер.
  import { useT } from '../../../lib/context'
  import { date, money } from '../../../lib/texts'
  import type { RefResponse, RefWithdraw } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { canWithdraw, decided, MAX_DETAILS, parseAmount, WithdrawFlow } from '../../model/withdraw.svelte'
  import Drawer from './Drawer.svelte'
  import I from './I.svelte'

  interface Props {
    w: RefWithdraw
    lang: string
    onchange: (r: RefResponse) => unknown
  }
  let { w, lang, onchange }: Props = $props()
  const t = useT()
  const flow = new WithdrawFlow({ ...useApp(), t }, (r) => onchange(r))
  const id = $props.id()
  const sum = (kop: number) => money($t, kop, lang)

  function next(ev: Event) {
    ev.preventDefault()
    flow.next(w)
  }
</script>

<h2 class="w-q">{$t('app.withdraw_title')}</h2>
<section class="w-group w-rise d3">
  <div class="w-row">
    <span class="w-sq lg" style:--c="var(--w-sq-green)"><I name="coin" /></span>
    <span class="w-t"><b>{$t('app.withdraw_available')}</b>{#if w.on && !w.open && !canWithdraw(w)}<small>{$t('app.withdraw_min', { min: sum(w.min) })}</small>{/if}</span>
    <span class="w-v"><b class="w-num">{sum(w.available)}</b></span>
  </div>
  {#if w.later && w.later_at}
    <div class="w-row">
      <span class="w-sq lg" style:--c="var(--w-sq-gray)"><I name="coin" /></span>
      <span class="w-t"><b>{$t('app.withdraw_later_title')}</b><small>{$t('app.withdraw_later_from', { date: date(w.later_at, lang) })}</small></span>
      <span class="w-v"><b class="w-num">{sum(w.later)}</b></span>
    </div>
  {/if}
  {#if w.open}
    <div class="w-row">
      <span class="w-sq lg" style:--c="var(--w-sq-orange)"><I name="clock" /></span>
      <span class="w-t"><b class="wrap">{$t('app.withdraw_open', { amount: sum(w.open.amount) })}</b><small>{$t('app.withdraw_open_hint')}</small></span>
    </div>
  {/if}
</section>
{#if flow.failure && !flow.step}<p class="w-error" role="alert">{flow.failure}</p>{/if}
{#if w.open}
  <button class="w-btn soft w-tap act" type="button" disabled={flow.busy} onclick={() => w.open && flow.cancel(w.open.id)}>{$t('app.withdraw_cancel')}</button>
{:else if canWithdraw(w)}
  <button class="w-btn soft w-tap act" type="button" onclick={() => flow.open(w)}>{$t('app.withdraw_btn')}</button>
{/if}
{#if decided(w).length}
  <h2 class="w-q">{$t('app.withdraw_history')}</h2>
  <section class="w-group">
    {#each decided(w) as x (x.id)}
      <div class="w-row">
        <span class="w-t"><b>{sum(x.amount)}</b><small>{date(x.created_at, lang)}</small></span>
        <span class="w-v st {x.status}">{$t('app.withdraw_status_' + x.status)}</span>
      </div>
    {/each}
  </section>
{/if}

{#if flow.step}
  <Drawer labelledby="{id}-t" onclose={() => flow.close()}>
    {#if flow.step === 'form'}
      <h2 class="w-title first" id="{id}-t">{$t('app.withdraw_title')}</h2>
      <form class="form" onsubmit={next}>
        <label class="w-group w-input" class:bad={!!flow.failure}>
          <span class="cap">{$t('app.withdraw_amount')}</span>
          <input type="text" inputmode="decimal" autocomplete="off" maxlength="12" bind:value={flow.amount} />
        </label>
        <p class="w-foot">{$t('app.withdraw_amount_hint', { min: sum(w.min), available: sum(w.available) })}</p>
        <label class="w-group w-input">
          <span class="cap">{$t('app.withdraw_details')}</span>
          <textarea rows="3" autocomplete="off" maxlength={MAX_DETAILS} bind:value={flow.details}></textarea>
        </label>
        <p class="w-foot">{$t('app.withdraw_details_hint')}</p>
        {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
        <button class="w-btn w-tap" type="submit">{$t('app.withdraw_next')}</button>
      </form>
    {:else}
      <h2 class="w-title first" id="{id}-t">{$t('app.withdraw_check')}</h2>
      <div class="form">
        <p class="big w-num">{sum(parseAmount(flow.amount))}</p>
        <p class="to">{flow.details.trim()}</p>
        <p class="w-foot">{$t('app.withdraw_check_hint')}</p>
        {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
        <button class="w-btn w-tap" type="button" disabled={flow.busy} onclick={() => flow.send()}>{$t('app.withdraw_send')}</button>
        <button class="w-btn soft w-tap" type="button" disabled={flow.busy} onclick={() => (flow.step = 'form')}>{$t('app.withdraw_edit')}</button>
      </div>
    {/if}
  </Drawer>
{/if}

<style>
  .act {
    width: 100%;
    margin-top: 12px;
  }
  .wrap {
    white-space: normal;
  }
  .st {
    color: var(--hint);
  }
  .st.paid {
    color: var(--ok);
  }
  .st.rejected {
    color: var(--danger);
  }
  .first {
    margin-top: 4px;
  }
  .form {
    display: grid;
    gap: 8px;
    margin-top: 16px;
    text-align: left;
  }
  .form .w-group {
    background: var(--bg);
  }
  textarea {
    width: 100%;
    min-height: 72px;
    margin-top: 2px;
    padding: 0;
    outline: none;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    resize: none;
  }
  .big {
    font-size: 30px;
    line-height: 36px;
    font-weight: 700;
    letter-spacing: -0.03em;
  }
  .to {
    overflow-wrap: anywhere;
    white-space: pre-line;
  }
  .form .w-btn:first-of-type {
    margin-top: 12px;
  }
</style>
