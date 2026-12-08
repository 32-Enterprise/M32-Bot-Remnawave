<script lang="ts">
  // Покупка одним экраном: кому, тариф и срок списками на выбор, промокод строкой; внизу итог, сколько на балансе
  // и кнопка. Не хватает денег: кнопка ведёт пополнить на разницу, выбор запоминает сервер (model/buy.svelte.ts).
  // Выбор держится в экране, а не в адресе: смена тарифа или срока не листает экран вверх.
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { date, money } from '../../../../lib/texts'
  import { useApp } from '../../../context'
  import { BuyFlow } from '../../../model/buy.svelte'
  import { buyChoice } from '../../../model/choice'
  import { tariffsLoader } from '../../../model/data'
  import { langOf } from '../../../model/fail'
  import { isLive } from '../../../model/home'
  import { featureOn } from '../../../model/sections'
  import PlanOpts from '../buy/PlanOpts.svelte'
  import TermGrid from '../buy/TermGrid.svelte'
  import Whom from '../buy/Whom.svelte'
  import Page from '../ui/Page.svelte'
  import { dayMonth, termText } from '../view'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app
  const me = app.me
  const flow = new BuyFlow({ ...app, t })
  const tariffs = tariffsLoader(app)

  let picked = $state<{ tariff: number; days: number } | null>(null)
  const want = $derived(picked ?? { tariff: Number(params.tariff ?? 0), days: Number(params.days ?? 0) })
  const m = $derived($me.status === 'ready' ? $me.data : null)
  const lang = $derived(langOf($me))
  const sub = $derived(m?.sub ?? null)
  const renewing = $derived(!!sub && isLive(sub) && !sub.trial)
  const list = $derived($tariffs.status === 'ready' ? $tariffs.data.tariffs : [])
  const choice = $derived(buyChoice(list, sub, want.tariff, want.days))
  const key = $derived(choice ? `${choice.tariff.id}/${choice.period.days}` : '')
  const quote = $derived(flow.quote.view === 'ready' ? flow.quote.q : null)

  $effect(() => {
    if (choice && key) void flow.loadQuote(choice.tariff.id, choice.period.days)
  })

  function pickTariff(id: number) {
    picked = { tariff: id, days: choice?.period.days ?? 0 }
  }
  function pickDays(days: number) {
    if (choice) picked = { tariff: choice.tariff.id, days }
  }
  function whom(gift: boolean) {
    if (gift) router.go(choice ? `/gift/${choice.tariff.id}/${choice.period.days}` : '/gift')
  }
</script>

{#snippet hint()}
  {#if sub}{$t('app.aura_now')} <b>{sub.tariff}</b> {$t('app.home_until', { date: dayMonth(sub.expires_at, lang) })}{/if}
{/snippet}

{#snippet dock()}
  {#if choice}
    <p class="sum">
      <span><b>{choice.tariff.name}</b> {$t('app.aura_on_term', { term: termText($t, choice.period.days) })}</span>
      {#if quote && quote.missing > 0}
        <span class="short num">{$t('app.aura_short_by', { amount: money($t, quote.missing, lang) })}</span>
      {:else if quote}
        <span class="num">{$t('app.aura_balance_is', { balance: money($t, quote.balance, lang) })}</span>
      {/if}
    </p>
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    <button class="btn wide" type="button" disabled={!quote || flow.busy} onclick={() => choice && flow.pay(choice.tariff.id, choice.period.days)}>
      {#if quote && quote.missing > 0}
        {$t('app.buy_topup_diff', { amount: money($t, quote.missing, lang) })}
      {:else}
        {$t('app.aura_pay', { price: money($t, quote?.price ?? choice.period.price, lang) })}
      {/if}
    </button>
  {/if}
{/snippet}

<Page title={$t(renewing ? 'app.aura_renew_title' : 'app.aura_buy_title')} hint={renewing ? hint : undefined} dock={choice ? dock : undefined}>
  {#if m && featureOn(m.features, 'gifts')}<Whom gift={false} onpick={whom} />{/if}
  <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
    {#snippet children(data)}
      {#if choice}
        <h2 class="au-sec small">{$t('app.buy_title')}</h2>
        <div class="au-rise au-d2">
          <PlanOpts tariffs={data.tariffs} selected={choice.tariff.id} own={renewing ? sub?.tariff_id : 0} {lang} onpick={pickTariff} />
        </div>
        <h2 class="au-sec small">{$t('app.buy_period_title')}</h2>
        <div class="au-rise au-d3">
          <TermGrid tariff={choice.tariff} selected={choice.period.days} {lang} onpick={pickDays} />
        </div>

        {#if flow.quote.view === 'error'}
          <p class="au-note error" role="alert">{flow.quote.text}</p>
          <button class="btn soft au-sm again" type="button" onclick={() => choice && flow.loadQuote(choice.tariff.id, choice.period.days)}>{$t('app.retry')}</button>
        {/if}
        {#if quote?.queued && quote.starts_at}<p class="au-note">{$t('app.buy_queued', { date: date(quote.starts_at, lang) })}</p>{/if}

        {#if m && featureOn(m.features, 'promo')}
          <button class="promo au-press au-rise au-d4" type="button" onclick={() => router.go('/promo')}>{$t('app.aura_have_promo')}</button>
        {/if}
      {/if}
    {/snippet}
  </Async>
</Page>

<style>
  .promo {
    appearance: none;
    min-height: 44px;
    margin-top: 12px;
    padding: 0 4px;
    border: 0;
    background: transparent;
    color: var(--link);
    font: 500 15px/1 var(--font);
    cursor: pointer;
  }
  .again {
    margin: 8px 4px 0;
  }
  .sum {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 12px;
    margin: 0 4px 10px;
    font-size: 14px;
    color: var(--hint);
  }
  .sum b {
    color: var(--text);
    font-weight: 500;
  }
  .short {
    color: var(--danger);
  }
  .error {
    margin: 0 4px 10px;
  }
</style>
