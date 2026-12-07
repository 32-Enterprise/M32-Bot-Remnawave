<script lang="ts">
  // Тарифы «Кошелька» на одном экране: себе или в подарок, тариф группой строк с кружком, срок плитками,
  // баланс и промокод, внизу итог и «Оплатить». Оплата подтверждается шторкой (BuyConfirm). Тариф и срок из
  // адреса выбраны сразу, иначе свой тариф абонента и его короткий срок. Расчёт и оплата в model/buy.svelte.ts.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { haptic } from '../../../lib/telegram'
  import { money } from '../../../lib/texts'
  import type { MeResponse, TariffView } from '../../../lib/types.gen'
  import { createLoader } from '../../../lib/view'
  import { useApp } from '../../context'
  import { BuyFlow, missing } from '../../model/buy.svelte'
  import { isLive, untilOf } from '../../model/home'
  import { shortestPeriod } from '../../model/period'
  import { featureOn } from '../../model/sections'
  import BuyConfirm from './BuyConfirm.svelte'
  import { dayMonth } from './format'
  import I from './I.svelte'
  import PeriodTiles from './PeriodTiles.svelte'
  import TariffRows from './TariffRows.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { ep, router, tg } = app
  const me = app.me
  const tariffs = createLoader(() => ep.tariffs())
  const flow = new BuyFlow({ ...app, t })

  // Выбор живёт на экране: смена тарифа или срока не трогает адрес и прокрутку. Пока не выбрано, из адреса.
  let pickedTariff = $state<number | null>(null)
  let pickedDays = $state<number | null>(null)
  const tariffId = $derived(pickedTariff ?? Number(params.tariff ?? 0))
  const days = $derived(pickedDays ?? Number(params.days ?? 0))
  let confirm = $state(false)

  function current(list: TariffView[], m: MeResponse) {
    const tr = list.find((x) => x.id === tariffId) ?? list.find((x) => x.id === m.sub?.tariff_id) ?? list[0]
    const p = tr?.periods.find((x) => x.days === days) ?? (tr ? shortestPeriod(tr.periods) : null)
    return { tr, p }
  }
  function pickTariff(x: TariffView) {
    haptic(tg, 'light')
    pickedTariff = x.id
    pickedDays = shortestPeriod(x.periods)?.days ?? 0
  }
  function open(id: number, d: number) {
    haptic(tg, 'light')
    confirm = true
    void flow.loadQuote(id, d)
  }
  const unlimited = (list: TariffView[]) => list.every((x) => x.traffic_bytes <= 0)
</script>

<main class="w-screen w-page">
  {#if $me.status === 'ready'}
    {@const m = $me.data}
    <header class="w-head w-rise">
      <h1>{$t('app.tab_tariffs')}</h1>
      {#if m.sub && isLive(m.sub)}<p>{$t('app.wallet_buy_now', { tariff: m.sub.tariff, date: dayMonth(untilOf(m.sub), m.lang) })}</p>{/if}
    </header>
    {#if featureOn(m.features, 'gifts')}
      <nav class="w-seg w-rise d1">
        <button class="on" type="button" aria-current="true"><I name="user" />{$t('app.wallet_self')}</button>
        <button type="button" onclick={() => router.replace('/gift')}><I name="gift" />{$t('app.wallet_as_gift')}</button>
      </nav>
    {/if}
    <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
      {#snippet children(d)}
        {@const { tr, p } = current(d.tariffs, m)}
        <h2 class="w-q">{$t('app.wallet_q_tariff')}</h2>
        <TariffRows tariffs={d.tariffs} lang={m.lang} selected={tr?.id} own={m.sub?.tariff_id} onpick={pickTariff} />
        {#if unlimited(d.tariffs)}<p class="w-foot">{$t('app.wallet_all_unlimited')}</p>{/if}
        {#if tr && p}
          <h2 class="w-q">{$t('app.wallet_q_period')}</h2>
          <PeriodTiles periods={tr.periods} selected={p.days} lang={m.lang} label={$t('app.wallet_q_period')} onpick={(x) => (pickedDays = x.days)} />
          {#if featureOn(m.features, 'balance')}
            {@const short = missing(p.price, m.balance)}
            <section class="w-group w-gap">
              <div class="w-row">
                <span class="w-sq" style:--c="var(--w-sq-green)"><I name="wallet" /></span>
                <span class="w-t">
                  <b>{$t('app.home_balance')}</b>
                  <small>{short > 0 ? $t('app.wallet_balance_short', { amount: money($t, short, m.lang) }) : $t('app.wallet_balance_enough')}</small>
                </span>
                <span class="w-v"><b class="w-num">{money($t, m.balance, m.lang)}</b></span>
              </div>
            </section>
          {/if}
          {#if featureOn(m.features, 'promo')}
            <section class="w-group w-gap">
              <button class="w-row link w-tap" type="button" onclick={() => router.go('/promo')}><I name="ticket" size="s20" /><span class="w-t">{$t('app.wallet_promo_row')}</span></button>
            </section>
          {/if}
          <div class="w-mainbar">
            <p class="note"><span>{$t('app.wallet_pick_sum', { tariff: tr.name, period: $t('app.buy_days', { days: p.days }) })}</span></p>
            <button class="w-btn w-tap" type="button" onclick={() => open(tr.id, p.days)}>{$t('app.trial_pay', { price: money($t, p.price, m.lang) })}</button>
          </div>
          {#if confirm}
            <BuyConfirm {flow} me={m} tariffId={tr.id} days={p.days} title={$t('app.wallet_pick_sum', { tariff: tr.name, period: $t('app.buy_days', { days: p.days }) })} onclose={() => (confirm = false)} />
          {/if}
        {/if}
      {/snippet}
    </Async>
  {/if}
</main>
