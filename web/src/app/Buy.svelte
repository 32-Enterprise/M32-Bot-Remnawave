<script lang="ts">
  // Покупка: тариф, срок, итог с ценой и балансом. Не хватает денег: недостача и «Пополнить на разницу».
  // Расчёт и оплата в model/buy.svelte.ts.
  import Async from '../lib/Async.svelte'
  import { useT } from '../lib/context'
  import { date, devices, money, traffic } from '../lib/texts'
  import { createLoader } from '../lib/view'
  import { useApp } from './context'
  import { BuyFlow, cheapest } from './model/buy.svelte'
  import { langOf } from './model/fail'
  import Screen from './Screen.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { ep, router } = app
  const me = app.me

  const tariffs = createLoader(() => ep.tariffs())
  const tariffId = $derived(Number(params.tariff ?? 0))
  const days = $derived(Number(params.days ?? 0))
  const lang = $derived(langOf($me))
  const flow = new BuyFlow({ ...app, t })

  $effect(() => {
    if (tariffId > 0 && days > 0) void flow.loadQuote(tariffId, days)
  })
</script>

<Screen title={$t('app.buy_title')}>
  <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
    {#snippet children(list)}
      {@const tr = list.tariffs.find((x) => x.id === tariffId)}
      {#if !tr}
        <div class="stack">
          {#each list.tariffs as x (x.id)}
            <button class="card plan" type="button" onclick={() => router.go(`/buy/${x.id}`)}>
              <span class="name">{x.name}</span>
              <span class="hint">{$t('app.buy_limits', { traffic: traffic($t, x.traffic_bytes), devices: devices($t, x.devices) })}</span>
              <span class="from num">{$t('app.buy_from', { price: money($t, cheapest(x), lang) })}</span>
            </button>
          {/each}
        </div>
      {:else if days === 0}
        <div class="card stack">
          <h2>{tr.name}</h2>
          <p class="hint">{$t('app.buy_limits', { traffic: traffic($t, tr.traffic_bytes), devices: devices($t, tr.devices) })}</p>
          <h2 class="sub">{$t('app.buy_period_title')}</h2>
          {#each tr.periods as p (p.days)}
            <button class="period" type="button" onclick={() => router.go(`/buy/${tr.id}/${p.days}`)}>
              <span>{$t('app.buy_days', { days: p.days })}</span>
              <b class="num">{money($t, p.price, lang)}</b>
            </button>
          {/each}
        </div>
      {:else}
        <div class="card stack">
          <h2>{tr.name}, {$t('app.buy_days', { days })}</h2>
          {#if flow.quote.view === 'loading'}
            <p class="hint" role="status">{$t('app.loading')}</p>
          {:else if flow.quote.view === 'error'}
            <p class="error" role="alert">{flow.quote.text}</p>
            <button class="btn wide soft" type="button" onclick={() => flow.loadQuote(tariffId, days)}>{$t('app.retry')}</button>
          {:else}
            {@const q = flow.quote.q}
            <dl class="sum">
              <div><dt>{$t('app.buy_price')}</dt><dd class="num">{money($t, q.price, lang)}</dd></div>
              <div><dt>{$t('app.buy_balance')}</dt><dd class="num">{money($t, q.balance, lang)}</dd></div>
              {#if q.missing > 0}
                <div class="miss"><dt>{$t('app.buy_missing')}</dt><dd class="num">{money($t, q.missing, lang)}</dd></div>
              {/if}
            </dl>
            {#if q.queued && q.starts_at}
              <p class="hint">{$t('app.buy_queued', { date: date(q.starts_at, lang) })}</p>
            {/if}
            {#if q.missing > 0}
              <button class="btn wide" type="button" disabled={flow.busy} onclick={() => flow.pay(tariffId, days)}>{$t('app.buy_topup_diff', { amount: money($t, q.missing, lang) })}</button>
            {:else}
              <button class="btn wide" type="button" disabled={flow.busy} onclick={() => flow.pay(tariffId, days)}>{$t('app.buy_pay')}</button>
            {/if}
            {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
          {/if}
        </div>
      {/if}
    {/snippet}
  </Async>
</Screen>

<style>
  .plan {
    appearance: none;
    display: flex;
    flex-direction: column;
    gap: 4px;
    width: 100%;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .plan:active {
    background: var(--surface-2);
  }
  .name {
    font-size: 19px;
    font-weight: 700;
  }
  .from {
    margin-top: 6px;
    font-weight: 650;
    color: var(--link);
  }
  .sub {
    margin-top: 8px;
  }
  .period {
    appearance: none;
    display: flex;
    justify-content: space-between;
    align-items: center;
    min-height: 52px;
    padding: 0 16px;
    border: 1.5px solid var(--line);
    border-radius: var(--radius-sm);
    background: var(--surface);
    color: var(--text);
    font: 500 16px/1 var(--font);
    cursor: pointer;
  }
  .period:active {
    background: var(--surface-2);
  }
  .sum {
    margin: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .sum div {
    display: flex;
    justify-content: space-between;
    padding: 10px 0;
    border-bottom: 1px solid var(--line);
  }
  .sum dt {
    color: var(--hint);
  }
  .sum dd {
    margin: 0;
    font-weight: 650;
  }
  .sum .miss dd {
    color: var(--danger);
  }
</style>
