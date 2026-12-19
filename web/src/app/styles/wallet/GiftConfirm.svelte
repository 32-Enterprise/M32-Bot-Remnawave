<script lang="ts">
  // Подтверждение подарка шторкой: знак сервиса с ценой, тариф и срок, откуда деньги, что получит друг и кнопка.
  // Не хватает: «Пополнить на разницу». Оплата в model/gift.svelte.ts.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { MeResponse, PeriodView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { missing } from '../../model/buy.svelte'
  import type { GiftFlow } from '../../model/gift.svelte'
  import Drawer from './Drawer.svelte'
  import I from './I.svelte'
  import Product from './Product.svelte'
  import Terms from './Terms.svelte'

  interface Props {
    flow: GiftFlow
    me: MeResponse
    tariffId: number
    period: PeriodView
    /** Тариф и срок словами для заголовка. */
    title: string
    onclose: () => void
  }
  let { flow, me, tariffId, period, title, onclose }: Props = $props()
  const t = useT()
  const { router } = useApp()
  const cash = (kop: number) => money($t, kop, me.lang)
  const short = $derived(missing(period.price, me.balance))
</script>

<Drawer labelledby="gift-title" {onclose}>
  <Product price={cash(period.price)} />
  <h2 class="w-title" id="gift-title">{title}</h2>
  <span class="w-who">
    <span class="w-sq" style:--c={short > 0 ? 'var(--w-sq-orange)' : 'var(--w-sq-green)'}><I name="wallet" /></span>
    {short > 0 ? $t('app.wallet_balance_short', { amount: cash(short) }) : $t('app.wallet_from_balance')}
  </span>
  <p class="w-say">{$t('app.wallet_gift_say')}</p>
  {#if short > 0}
    <button class="w-btn w-tap" type="button" onclick={() => router.go(`/topup/${short}`)}>{$t('app.buy_topup_diff', { amount: cash(short) })}</button>
  {:else}
    <button class="w-btn w-tap" type="button" disabled={flow.busy} onclick={() => flow.pay(tariffId, period.days, period.price)}>{$t('app.gift_pay')}</button>
  {/if}
  {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
  <Terms {me} />
</Drawer>
