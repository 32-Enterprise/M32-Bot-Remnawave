<script lang="ts">
  // Подарок «Кошелька»: себе или в подарок, тариф группой строк, срок плитками, баланс, свои подарки и «У меня
  // есть подарок», внизу итог и «Подарить». Оплата подтверждается шторкой (GiftConfirm), готовый подарок
  // показывается ссылкой с QR-кодом (GiftReady). Покупка, показ заново и возврат в model/gift.svelte.ts.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { haptic } from '../../../lib/telegram'
  import { money } from '../../../lib/texts'
  import type { TariffView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { missing } from '../../model/buy.svelte'
  import { buyChoice } from '../../model/choice'
  import { giftTariffsLoader, giftsLoader } from '../../model/data'
  import { GiftFlow } from '../../model/gift.svelte'
  import GiftConfirm from './GiftConfirm.svelte'
  import GiftMine from './GiftMine.svelte'
  import GiftReady from './GiftReady.svelte'
  import Head from './Head.svelte'
  import I from './I.svelte'
  import PeriodTiles from './PeriodTiles.svelte'
  import TariffRows from './TariffRows.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router, tg } = app
  const me = app.me
  const tariffs = giftTariffsLoader(app)
  const gifts = giftsLoader(app)
  const flow = new GiftFlow({ ...app, t }, gifts, tariffs)

  // Выбор живёт на экране, как у тарифов: смена не трогает адрес и прокрутку.
  let pickedTariff = $state<number | null>(null)
  let pickedDays = $state<number | null>(null)
  const tariffId = $derived(pickedTariff ?? Number(params.tariff ?? 0))
  const days = $derived(pickedDays ?? Number(params.days ?? 0))
  let confirm = $state(false)

  const list = $derived($tariffs.status === 'ready' ? $tariffs.data.tariffs : [])
  const choice = $derived(buyChoice(list, null, tariffId, days))
  function pickTariff(x: TariffView) {
    haptic(tg, 'light')
    pickedDays = choice?.period.days ?? 0
    pickedTariff = x.id
  }
</script>

<main class="w-screen w-page">
  {#if flow.bought}
    <GiftReady bought={flow.bought} />
  {:else if $me.status === 'ready'}
    {@const m = $me.data}
    <Head title={$t('app.gift_title')} hint={$t('app.gift_hint')} />
    <nav class="w-seg w-rise d1">
      <button type="button" onclick={() => router.replace('/buy')}><I name="user" />{$t('app.wallet_self')}</button>
      <button class="on" type="button" aria-current="true"><I name="gift" />{$t('app.wallet_as_gift')}</button>
    </nav>
    <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
      {#snippet children(d)}
        {@const tr = choice?.tariff}
        {@const p = choice?.period}
        <h2 class="w-q">{$t('app.wallet_q_tariff')}</h2>
        <TariffRows tariffs={d.tariffs} lang={m.lang} selected={tr?.id} onpick={pickTariff} />
        {#if tr && p}
          {@const short = missing(p.price, m.balance)}
          {@const title = $t('app.wallet_pick_sum', { tariff: tr.name, period: $t('app.buy_days', { days: p.days }) })}
          <h2 class="w-q">{$t('app.wallet_q_period')}</h2>
          <PeriodTiles periods={tr.periods} selected={p.days} lang={m.lang} label={$t('app.wallet_q_period')} onpick={(x) => (pickedDays = x.days)} />
          <section class="w-group w-gap">
            <div class="w-row">
              <span class="w-sq" style:--c="var(--w-sq-green)"><I name="wallet" /></span>
              <span class="w-t">
                <b>{$t('app.home_balance')}</b>
                <small>{short > 0 ? $t('app.wallet_balance_short', { amount: money($t, short, m.lang) }) : $t('app.wallet_balance_gift')}</small>
              </span>
              <span class="w-v"><b class="w-num">{money($t, m.balance, m.lang)}</b></span>
            </div>
          </section>
          <GiftMine {flow} {gifts} lang={m.lang} />
          <section class="w-group w-gap">
            <button class="w-row link w-tap" type="button" onclick={() => router.go('/gift/claim')}><I name="ticket" size="s20" /><span class="w-t">{$t('app.gift_claim_open')}</span></button>
          </section>
          <div class="w-mainbar">
            <p class="note"><span>{title}</span></p>
            <button class="w-btn w-tap" type="button" onclick={() => (confirm = true)}>{$t('app.wallet_gift_pay', { price: money($t, p.price, m.lang) })}</button>
          </div>
          {#if confirm}
            <GiftConfirm {flow} me={m} tariffId={tr.id} period={p} {title} onclose={() => (confirm = false)} />
          {/if}
        {/if}
      {/snippet}
    </Async>
  {/if}
</main>
