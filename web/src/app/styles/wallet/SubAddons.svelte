<script lang="ts">
  // Докупка к подписке строками с ценой: трафик пакетами и место для устройства. Нажатие спрашивает шторкой,
  // не хватает денег: «Пополнить на разницу».
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import type { SubActions } from '../../model/sub.svelte'
  import Ask from './Ask.svelte'
  import I from './I.svelte'

  interface Props {
    act: SubActions
    me: MeResponse
  }
  let { act, me }: Props = $props()
  const t = useT()
  const { router } = useApp()

  interface Addon {
    what: string
    price: number
    buy: () => Promise<void>
  }
  let asked = $state<Addon | null>(null)
  const cash = (kop: number) => money($t, kop, me.lang)

  async function buy(a: Addon) {
    await a.buy()
    if (!act.failure) asked = null
  }
  function close() {
    asked = null
    act.failure = ''
  }
</script>

{#if me.addons.traffic.length > 0 || me.addons.device_price > 0}
  {@const list = [
    ...me.addons.traffic.map((p) => ({ what: $t('app.sub_add_traffic', { gb: p.gb }), price: p.price, buy: () => act.buyTraffic(p.gb) })),
    ...(me.addons.device_price > 0 ? [{ what: $t('app.sub_add_device'), price: me.addons.device_price, buy: () => act.buyDevice() }] : []),
  ]}
  <h2 class="w-q">{$t('app.sub_addons')}</h2>
  <section class="w-group">
    {#each list as a (a.what)}
      <button class="w-row w-tap" type="button" onclick={() => (asked = a)}>
        <span class="w-sq" style:--c="var(--w-sq-cyan)"><I name="plus" /></span>
        <span class="w-t"><b>{a.what}</b></span>
        <span class="w-v"><b class="w-num">{cash(a.price)}</b></span>
        <I name="chev" chev />
      </button>
    {/each}
  </section>
  <p class="w-foot">{$t('app.sub_addons_hint')}</p>
{/if}

{#if asked}
  {@const a = asked}
  <Ask
    id="sub-addon"
    icon="plus"
    color="var(--w-sq-cyan)"
    title={$t('app.wallet_addon_q', { what: a.what, price: cash(a.price) })}
    say={$t('app.sub_addons_hint')}
    yes={$t('app.trial_pay', { price: cash(a.price) })}
    busy={act.busy}
    failure={act.failure}
    onyes={() => buy(a)}
    onclose={close}
  >
    {#if act.missing > 0}
      <button class="w-btn w-tap topup" type="button" onclick={() => router.go(`/topup/${act.missing}`)}>{$t('app.buy_topup_diff', { amount: cash(act.missing) })}</button>
    {/if}
  </Ask>
{/if}

<style>
  .topup {
    margin-bottom: 8px;
  }
</style>
