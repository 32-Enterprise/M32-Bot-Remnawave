<script lang="ts">
  // Покупка вида «Карта»: «Себе / В подарок», лента карт-тарифов, сетка срока, оплата с баланса и нижняя кнопка.
  // Выбор живёт на экране (адрес задаёт только начальный). Расчёт и оплата в model/buy.svelte.ts: не хватает денег,
  // кнопка «Пополнить на разницу» ведёт на пополнение, выбор запоминает сервер.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { date, money, traffic } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { BuyFlow } from '../../model/buy.svelte'
  import { bestSaving, buyChoice } from '../../model/choice'
  import { tariffsLoader } from '../../model/data'
  import { isLive, untilOf } from '../../model/home'
  import { featureOn } from '../../model/sections'
  import Bar from './Bar.svelte'
  import Block from './Block.svelte'
  import { around, dayMonth, MARK, termText } from './format'
  import Icon from './Icon.svelte'
  import List from './List.svelte'
  import Page from './Page.svelte'
  import Rail from './Rail.svelte'
  import Row from './Row.svelte'
  import Seg from './Seg.svelte'
  import SkRows from './SkRows.svelte'
  import Terms from './Terms.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app
  const me = app.me
  const tariffs = tariffsLoader(app)
  const flow = new BuyFlow({ ...app, t })

  let tariff = $state(0)
  let days = $state(0)
  const m = $derived($me.status === 'ready' ? $me.data : null)
  const lang = $derived(m?.lang ?? 'ru')
  const list = $derived($tariffs.status === 'ready' ? $tariffs.data.tariffs : [])
  const pick = $derived(buyChoice(list, m?.sub ?? null, tariff || Number(params.tariff ?? 0), days || Number(params.days ?? 0)))
  const pickId = $derived(pick?.tariff.id ?? 0)
  const pickDays = $derived(pick?.period.days ?? 0)
  $effect(() => {
    if (pickId > 0 && pickDays > 0) void flow.loadQuote(pickId, pickDays)
  })
  const q = $derived(flow.quote.view === 'ready' ? flow.quote.q : null)
  const live = $derived(m?.sub && isLive(m.sub) ? m.sub : null)
  const now = $derived(live ? around($t('app.card_now', { tariff: MARK, date: dayMonth(untilOf(live), lang) })) : null)
  const sum = $derived(pick ? around($t('app.card_pick_sum', { tariff: MARK, term: termText($t, pick.period.days) })) : null)
</script>

<Page title={$t('app.card_plans_title')} back flow>
  {#if m && featureOn(m.features, 'gifts')}
    <Seg items={[{ key: 'me', text: $t('app.card_for_me') }, { key: 'gift', text: $t('app.card_as_gift') }]} value="me" label={$t('app.card_whom')} onpick={() => router.go('/gift')} />
  {/if}
  {#if live && now}
    <p class="lead rise d1">
      {now[0]}<b>{live.tariff || $t('app.sub_imported')}</b>{now[1]}
      {#if q?.queued && q.starts_at}{$t('app.buy_queued', { date: date(q.starts_at, lang) })}{:else if q && pick?.tariff.id === live.tariff_id}{$t('app.card_adds')}{/if}
    </p>
  {/if}

  <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
    {#snippet children(data)}
      {#if pick && m}
        {@const best = bestSaving(pick.tariff)}
        <Rail tariffs={data.tariffs} value={pick.tariff.id} current={live?.tariff_id} brand={m.app_name} {lang} label={$t('app.buy_title')} onpick={(id) => (tariff = id)} />
        <p class="perks rise d2"><Icon name="infinity" size={16} />{$t('app.card_traffic', { traffic: traffic($t, pick.tariff.traffic_bytes) })}</p>

        <Block title={$t('app.buy_period_title')} note={best > 0 ? $t('app.card_save_upto', { n: best }) : ''} class="d3">
          <Terms periods={pick.tariff.periods} value={pick.period.days} {lang} label={$t('app.buy_period_title')} onpick={(d) => (days = d)} />
        </Block>

        <Block title={$t('app.pay_title')} class="d4">
          {#if q}
            <List>
              <Row icon="wallet" title={$t('app.card_from_balance')} sub={$t('app.card_on_balance', { amount: money($t, q.balance, lang) })} subWarn={q.missing > 0 ? $t('app.card_short', { amount: money($t, q.missing, lang) }) : ''} />
            </List>
            {#if q.missing > 0}<p class="note">{$t('app.card_topup_next')}</p>{/if}
          {:else if flow.quote.view === 'error'}
            <p class="error" role="alert">{flow.quote.text}</p>
            <button class="btn wide soft" type="button" onclick={() => flow.loadQuote(pick.tariff.id, pick.period.days)}>{$t('app.retry')}</button>
          {:else}
            <SkRows n={1} />
          {/if}
          {#if featureOn(m.features, 'promo')}
            <button class="row-link" type="button" onclick={() => router.go('/promo')}><Icon name="ticket" size={20} />{$t('app.card_promo_row')}</button>
          {/if}
        </Block>
      {/if}
    {/snippet}
  </Async>
</Page>

<Bar>
  {#if pick && sum}
    <p class="sum">
      <span>{sum[0]}<b>{pick.tariff.name}</b>{sum[1]}</span>
      {#if q}<span class="num">{$t('app.card_total', { price: money($t, q.price, lang) })}</span>{/if}
    </p>
  {/if}
  {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
  <button class="btn wide" type="button" disabled={!q || !pick || flow.busy} onclick={() => pick && flow.pay(pick.tariff.id, pick.period.days)}>
    {#if q && q.missing > 0}{$t('app.buy_topup_diff', { amount: money($t, q.missing, lang) })}{:else}{$t('app.card_pay', { price: q ? money($t, q.price, lang) : '' })}{/if}
  </button>
</Bar>

<style>
  .lead {
    margin-top: 12px;
    color: var(--hint);
    font: 400 15px/21px var(--font);
    text-wrap: pretty;
  }
  .lead b {
    color: var(--text);
    font-weight: 600;
  }
  .perks {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 6px;
    margin-top: -18px;
    color: var(--hint);
    font: 500 13px/18px var(--font);
  }
  .note {
    margin: 8px 4px 0;
    color: var(--hint);
    font: 400 13px/18px var(--font);
  }
  .row-link {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 48px;
    margin-top: 4px;
    padding: 0 4px;
    border: 0;
    background: none;
    color: var(--link);
    font: 500 15px/20px var(--font);
    cursor: pointer;
  }
  .sum {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 12px;
    margin: 0 4px 4px;
    color: var(--hint);
    font: 400 13px/18px var(--font);
  }
  .sum b {
    color: var(--text);
    font-weight: 500;
  }
  .error {
    color: var(--danger);
    font: 400 14px/19px var(--font);
  }
</style>
