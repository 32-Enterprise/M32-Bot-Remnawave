<script lang="ts">
  // Вывод денег за друзей «Света» под сводкой «Друзей»: сколько можно вывести, что станет доступно позже (бонусы
  // на удержании), открытая заявка с «Отменить заявку»
  // или «Вывести», короткая история строками. Шторка: сумма и реквизиты, потом проверка заявки. Логика
  // в model/withdraw.svelte.ts, решает всё сервер.
  import { useT } from '../../../../lib/context'
  import { date, money } from '../../../../lib/texts'
  import type { RefResponse, RefWithdraw } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { canWithdraw, decided, MAX_DETAILS, parseAmount, WithdrawFlow } from '../../../model/withdraw.svelte'
  import Sheet from '../ui/Sheet.svelte'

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

<section class="card au-rise au-d3">
  <p class="avail"><span>{$t('app.withdraw_available')}</span><b class="num">{sum(w.available)}</b></p>
  {#if w.later && w.later_at}<p class="hint">{$t('app.withdraw_later', { amount: sum(w.later), date: date(w.later_at, lang) })}</p>{/if}
  {#if w.open}
    <p class="open"><b>{$t('app.withdraw_open', { amount: sum(w.open.amount) })}</b>{$t('app.withdraw_open_hint')}</p>
    <button class="btn wide ghost" type="button" disabled={flow.busy} onclick={() => w.open && flow.cancel(w.open.id)}>{$t('app.withdraw_cancel')}</button>
  {:else if canWithdraw(w)}
    <button class="btn wide" type="button" onclick={() => flow.open(w)}>{$t('app.withdraw_btn')}</button>
  {:else if w.on}
    <p class="hint">{$t('app.withdraw_min', { min: sum(w.min) })}</p>
  {/if}
  {#if flow.failure && !flow.step}<p class="error" role="alert">{flow.failure}</p>{/if}
</section>
{#if decided(w).length}
  <h2 class="sub">{$t('app.withdraw_history')}</h2>
  <dl class="hist">
    {#each decided(w) as x (x.id)}
      <div><dt><b>{$t('app.withdraw_status_' + x.status)}</b><span>{date(x.created_at, lang)}</span></dt><dd class="num">{sum(x.amount)}</dd></div>
    {/each}
  </dl>
{/if}

{#if flow.step}
  <Sheet label={$t('app.withdraw_title')} onclose={() => flow.close()}>
    {#if flow.step === 'form'}
      <form onsubmit={next}>
        <h2>{$t('app.withdraw_title')}</h2>
        <label class="lbl" for="{id}-a">{$t('app.withdraw_amount')}</label>
        <input id="{id}-a" class="field" type="text" inputmode="decimal" autocomplete="off" maxlength="12" bind:value={flow.amount} />
        <p>{$t('app.withdraw_amount_hint', { min: sum(w.min), available: sum(w.available) })}</p>
        <label class="lbl" for="{id}-d">{$t('app.withdraw_details')}</label>
        <textarea id="{id}-d" class="field area" rows="3" autocomplete="off" maxlength={MAX_DETAILS} bind:value={flow.details}></textarea>
        <p>{$t('app.withdraw_details_hint')}</p>
        {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
        <div class="acts"><button class="btn wide" type="submit">{$t('app.withdraw_next')}</button></div>
      </form>
    {:else}
      <div class="check">
        <h2>{$t('app.withdraw_check')}</h2>
        <p class="big num">{sum(parseAmount(flow.amount))}</p>
        <p class="to">{flow.details.trim()}</p>
        <p>{$t('app.withdraw_check_hint')}</p>
        {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
        <div class="acts">
          <button class="btn wide" type="button" disabled={flow.busy} onclick={() => flow.send()}>{$t('app.withdraw_send')}</button>
          <button class="btn wide ghost" type="button" disabled={flow.busy} onclick={() => (flow.step = 'form')}>{$t('app.withdraw_edit')}</button>
        </div>
      </div>
    {/if}
  </Sheet>
{/if}

<style>
  .card {
    display: grid;
    gap: 12px;
    margin-top: 24px;
    padding: 16px;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
  }
  .avail {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 12px;
    margin: 0;
    color: var(--hint);
    font-size: 16px;
  }
  .avail b {
    color: var(--text);
    font-size: 20px;
    font-weight: 600;
    letter-spacing: -0.02em;
  }
  .open {
    display: grid;
    gap: 4px;
    margin: 0;
    color: var(--hint);
    font-size: 14px;
  }
  .open b {
    color: var(--text);
    font-size: 16px;
    font-weight: 500;
  }
  .hint {
    margin: 0;
    color: var(--hint);
    font-size: 14px;
  }
  .sub {
    margin: 24px 4px 0;
    color: var(--hint);
    font-size: 13px;
    font-weight: 500;
  }
  .hist {
    margin: 4px 4px 0;
  }
  .hist div {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 0;
    border-bottom: 1px solid var(--au-hair);
    font-size: 15px;
  }
  .hist dt {
    display: grid;
    gap: 2px;
  }
  .hist dt b {
    font-weight: 500;
  }
  .hist dt span {
    color: var(--hint);
    font-size: 13px;
  }
  .hist dd {
    margin: 0;
    font-weight: 500;
  }
  form,
  .check {
    text-align: left;
  }
  h2 {
    margin: 20px 40px 16px 4px;
    font-size: 22px;
    font-weight: 600;
    letter-spacing: -0.025em;
  }
  .lbl {
    display: block;
    margin: 12px 4px 8px;
    color: var(--hint);
    font-size: 13px;
    font-weight: 500;
  }
  .field {
    width: 100%;
    padding: 0 16px;
  }
  .area {
    min-height: 88px;
    padding: 14px 16px;
    font: inherit;
    resize: none;
  }
  p {
    margin: 8px 4px 0;
    color: var(--hint);
    font-size: 14px;
  }
  .big {
    color: var(--text);
    font-size: 30px;
    font-weight: 600;
    letter-spacing: -0.03em;
  }
  .to {
    color: var(--text);
    font-size: 16px;
    overflow-wrap: anywhere;
    white-space: pre-line;
  }
  .error {
    color: var(--danger);
  }
  .acts {
    display: grid;
    gap: 8px;
    margin-top: 20px;
  }
</style>
