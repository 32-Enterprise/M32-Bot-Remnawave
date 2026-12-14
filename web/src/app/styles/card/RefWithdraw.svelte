<script lang="ts">
  // Вывод денег за друзей вида «Карта» под цифрами «Друзей»: сколько можно вывести, что станет доступно позже
  // (бонусы на удержании) и «Вывести», открытая заявка
  // с «Отменить заявку», короткая история. Шторка: сумма и реквизиты, потом проверка заявки. Логика
  // в model/withdraw.svelte.ts, решает всё сервер.
  import { useT } from '../../../lib/context'
  import { date, money } from '../../../lib/texts'
  import type { RefResponse, RefWithdraw } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { canWithdraw, decided, MAX_DETAILS, parseAmount, WithdrawFlow } from '../../model/withdraw.svelte'
  import Sheet from './Sheet.svelte'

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

<section class="wd rise d3">
  <p class="avail"><span>{$t('app.withdraw_available')}</span><b class="num">{sum(w.available)}</b></p>
  {#if w.later && w.later_at}<p class="p later">{$t('app.withdraw_later', { amount: sum(w.later), date: date(w.later_at, lang) })}</p>{/if}
  {#if w.open}
    <div class="open">
      <b>{$t('app.withdraw_open', { amount: sum(w.open.amount) })}</b>
      <p class="p">{$t('app.withdraw_open_hint')}</p>
      <button class="btn soft wide" type="button" disabled={flow.busy} onclick={() => w.open && flow.cancel(w.open.id)}>{$t('app.withdraw_cancel')}</button>
    </div>
  {:else if canWithdraw(w)}
    <button class="btn soft wide" type="button" onclick={() => flow.open(w)}>{$t('app.withdraw_btn')}</button>
  {:else if w.on}
    <p class="p">{$t('app.withdraw_min', { min: sum(w.min) })}</p>
  {/if}
  {#if flow.failure && !flow.step}<p class="error" role="alert">{flow.failure}</p>{/if}
  {#if decided(w).length}
    <h2 class="sub">{$t('app.withdraw_history')}</h2>
    <ul class="hist">
      {#each decided(w) as x (x.id)}
        <li><span class="when">{date(x.created_at, lang)}</span><b class="num">{sum(x.amount)}</b><span class="st {x.status}">{$t('app.withdraw_status_' + x.status)}</span></li>
      {/each}
    </ul>
  {/if}
</section>

{#if flow.step}
  <Sheet label={$t('app.withdraw_title')} onclose={() => flow.close()}>
    {#if flow.step === 'form'}
      <form class="form" onsubmit={next}>
        <h2 class="h">{$t('app.withdraw_title')}</h2>
        <label class="lbl" for="{id}-a">{$t('app.withdraw_amount')}</label>
        <input id="{id}-a" class="field" type="text" inputmode="decimal" autocomplete="off" maxlength="12" bind:value={flow.amount} />
        <p class="p">{$t('app.withdraw_amount_hint', { min: sum(w.min), available: sum(w.available) })}</p>
        <label class="lbl" for="{id}-d">{$t('app.withdraw_details')}</label>
        <textarea id="{id}-d" class="field area" rows="3" autocomplete="off" maxlength={MAX_DETAILS} bind:value={flow.details}></textarea>
        <p class="p">{$t('app.withdraw_details_hint')}</p>
        {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
        <div class="btns">
          <button class="btn wide" type="submit">{$t('app.withdraw_next')}</button>
        </div>
      </form>
    {:else}
      <div class="form">
        <h2 class="h">{$t('app.withdraw_check')}</h2>
        <p class="big num">{sum(parseAmount(flow.amount))}</p>
        <p class="to">{flow.details.trim()}</p>
        <p class="p">{$t('app.withdraw_check_hint')}</p>
        {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
        <div class="btns">
          <button class="btn wide" type="button" disabled={flow.busy} onclick={() => flow.send()}>{$t('app.withdraw_send')}</button>
          <button class="btn soft wide" type="button" disabled={flow.busy} onclick={() => (flow.step = 'form')}>{$t('app.withdraw_edit')}</button>
        </div>
      </div>
    {/if}
  </Sheet>
{/if}

<style>
  .wd {
    margin-top: 28px;
    padding-top: 20px;
    box-shadow: inset 0 1px 0 var(--hair);
  }
  .avail {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 12px;
    margin-bottom: 14px;
    color: var(--hint);
    font: 400 15px/20px var(--font);
  }
  .avail b {
    color: var(--text);
    font: 620 22px/28px var(--font);
    letter-spacing: -0.02em;
  }
  .open {
    display: grid;
    gap: 8px;
    font: 500 16px/22px var(--font);
  }
  .open .btn {
    margin-top: 6px;
  }
  .sub {
    margin-top: 24px;
    color: var(--hint);
    font: 500 13px/18px var(--font);
  }
  .hist {
    margin: 6px 0 0;
    padding: 0;
    list-style: none;
  }
  .hist li {
    display: grid;
    grid-template-columns: auto 1fr auto;
    gap: 12px;
    padding: 10px 0;
    box-shadow: inset 0 -1px 0 var(--hair);
    font: 400 15px/20px var(--font);
  }
  .hist b {
    font-weight: 600;
    text-align: right;
  }
  .when,
  .st {
    color: var(--hint);
  }
  .st.paid {
    color: var(--ok, var(--text));
  }
  .st.rejected {
    color: var(--danger);
  }
  .h {
    font: 600 22px/28px var(--font);
    letter-spacing: -0.02em;
  }
  .lbl {
    display: block;
    margin-top: 16px;
    color: var(--hint);
    font: 500 13px/18px var(--font);
  }
  .field {
    width: 100%;
    margin-top: 6px;
    padding: 0 16px;
  }
  .area {
    min-height: 88px;
    padding: 12px 16px;
    font: 400 16px/22px var(--font);
    resize: none;
  }
  .p {
    margin: 8px 0 0;
    color: var(--hint);
    font: 400 15px/20px var(--font);
    text-wrap: pretty;
  }
  .p.later {
    margin: -6px 0 16px;
  }
  .big {
    margin-top: 16px;
    font: 620 30px/36px var(--font);
    letter-spacing: -0.03em;
  }
  .to {
    margin-top: 8px;
    font: 500 16px/22px var(--font);
    overflow-wrap: anywhere;
    white-space: pre-line;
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
