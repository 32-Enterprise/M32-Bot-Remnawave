<script lang="ts">
  // Платный пробный «Кошелька» одним экраном: цена и срок пробного в шапке, тариф после него группой строк,
  // срок плитками, внизу итог и «Оплатить», оплата подтверждается шторкой (TrialConfirm). Тариф и срок из
  // адреса выбраны сразу, иначе свой тариф абонента и его короткий срок. Оплата в model/trial.svelte.ts.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { haptic } from '../../../lib/telegram'
  import { money } from '../../../lib/texts'
  import type { MeResponse, TariffView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { tariffsLoader } from '../../model/data'
  import { shortestPeriod } from '../../model/period'
  import { PaidTrial } from '../../model/trial.svelte'
  import PeriodTiles from './PeriodTiles.svelte'
  import TariffRows from './TariffRows.svelte'
  import TrialConfirm from './TrialConfirm.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { tg } = app
  const me = app.me
  const tariffs = tariffsLoader(app)
  const flow = new PaidTrial({ ...app, t })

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
</script>

<main class="w-screen w-page">
  {#if $me.status === 'ready'}
    {@const m = $me.data}
    {@const offer = m.paid_trial}
    <header class="w-head w-rise">
      <h1>{$t('app.trial_title')}</h1>
      <p>{offer ? $t('app.trial_intro', { price: money($t, offer.price, m.lang), days: offer.days }) : $t('app.trial_unavailable')}</p>
    </header>
    {#if offer}
      <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
        {#snippet children(d)}
          {@const { tr, p } = current(d.tariffs, m)}
          <h2 class="w-q">{$t('app.wallet_q_tariff')}</h2>
          <TariffRows tariffs={d.tariffs} lang={m.lang} selected={tr?.id} own={m.sub?.tariff_id} onpick={pickTariff} />
          {#if tr && p}
            <h2 class="w-q">{$t('app.trial_period_title')}</h2>
            <PeriodTiles periods={tr.periods} selected={p.days} lang={m.lang} label={$t('app.trial_period_title')} onpick={(x) => (pickedDays = x.days)} />
            <div class="w-mainbar">
              <p class="note"><span>{$t('app.trial_confirm', { days: offer.days, tariff: tr.name })}</span></p>
              <button class="w-btn w-tap" type="button" onclick={() => (confirm = true)}>{$t('app.trial_pay', { price: money($t, offer.price, m.lang) })}</button>
            </div>
            {#if confirm}
              <TrialConfirm {flow} me={m} {offer} tariffId={tr.id} tariff={tr.name} days={p.days} onclose={() => (confirm = false)} />
            {/if}
          {/if}
        {/snippet}
      </Async>
    {/if}
  {/if}
</main>
