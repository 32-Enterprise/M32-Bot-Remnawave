<script lang="ts">
  // Подтверждение платного пробного шторкой: знак сервиса с ценой пробного, что будет после него, откуда деньги
  // и кнопка. Не хватает: «Пополнить на разницу», выбор сервер запомнит. Оплата в model/trial.svelte.ts.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { MeResponse, PaidTrialView } from '../../../lib/types.gen'
  import { missing } from '../../model/buy.svelte'
  import type { PaidTrial } from '../../model/trial.svelte'
  import Drawer from './Drawer.svelte'
  import I from './I.svelte'
  import Product from './Product.svelte'
  import Terms from './Terms.svelte'

  interface Props {
    flow: PaidTrial
    me: MeResponse
    offer: PaidTrialView
    tariffId: number
    tariff: string
    days: number
    onclose: () => void
  }
  let { flow, me, offer, tariffId, tariff, days, onclose }: Props = $props()
  const t = useT()
  const cash = (kop: number) => money($t, kop, me.lang)
  const short = $derived(missing(offer.price, me.balance))
</script>

<Drawer labelledby="trial-title" {onclose}>
  <Product price={cash(offer.price)} />
  <h2 class="w-title" id="trial-title">{$t('app.trial_confirm', { days: offer.days, tariff })}</h2>
  <span class="w-who">
    <span class="w-sq" style:--c={short > 0 ? 'var(--w-sq-orange)' : 'var(--w-sq-green)'}><I name="wallet" /></span>
    {short > 0 ? $t('app.wallet_balance_short', { amount: cash(short) }) : $t('app.wallet_from_balance')}
  </span>
  <p class="w-say">{$t('app.trial_after', { tariff, days })}</p>
  <button class="w-btn w-tap" type="button" disabled={flow.busy} onclick={() => flow.pay(tariffId, days, offer.price)}>
    {short > 0 ? $t('app.buy_topup_diff', { amount: cash(short) }) : $t('app.trial_pay', { price: cash(offer.price) })}
  </button>
  {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
  <Terms {me} />
</Drawer>
