<script lang="ts">
  // Две плитки главной: устройства (занято из предела и шкала мест) и баланс (хватит ли на продление).
  // Выключенный раздел пропадает, одна плитка встаёт во всю ширину. Список устройств грузит главная.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { DevicesResponse, MeResponse, PeriodView } from '../../../lib/types.gen'
  import type { Loader } from '../../../lib/view'
  import { useApp } from '../../context'
  import { missing } from '../../model/buy.svelte'
  import I from './I.svelte'
  import Money from './Money.svelte'

  interface Props {
    me: MeResponse
    /** Показывать устройства: доступ есть и раздел включён. */
    devices: boolean
    /** Показывать баланс: раздел включён. */
    balance: boolean
    /** Срок, которым продлевается подписка: по его цене подпись под балансом. */
    period: PeriodView | null
    /** Устройства абонента: грузит главная, их видит и плашка предупреждения. */
    list: Loader<DevicesResponse>
  }
  let { me, devices, balance, period, list }: Props = $props()
  const t = useT()
  const { router } = useApp()
  const used = $derived($list.status === 'ready' ? $list.data.devices.length : null)
  const max = $derived(me.sub?.devices ?? 0)
  const short = $derived(period ? missing(period.price, me.balance) : null)
</script>

<div class="w-tiles">
  {#if devices}
    <button class="w-tile w-tap" type="button" onclick={() => router.go('/devices')}>
      <span class="k">{$t('app.tile_devices')}<I name="chev" chev /></span>
      {#if used === null}
        <span class="val"><i class="w-sk wait"></i></span>
      {:else}
        <span class="val w-num">{used}{#if max > 0}{' '}<small>{$t('app.wallet_of', { max })}</small>{/if}</span>
      {/if}
      {#if max > 0 && max <= 10}
        <span class="w-meter" style:--n={max} aria-hidden="true">
          {#each { length: max }, i (i)}<i class:on={used !== null && i < used}></i>{/each}
        </span>
      {:else}
        <span class="note">{$t('app.unlimited')}</span>
      {/if}
    </button>
  {/if}
  {#if balance}
    <button class="w-tile w-tap" type="button" onclick={() => router.go('/topup')}>
      <span class="k">{$t('app.home_balance')}<I name="chev" chev /></span>
      <span class="val w-num"><Money kop={me.balance} lang={me.lang} /></span>
      <span class="note">
        {#if short === 0}{$t('app.wallet_balance_enough')}{:else if short !== null}{$t('app.wallet_balance_short', { amount: money($t, short, me.lang) })}{/if}
      </span>
    </button>
  {/if}
</div>

<style>
  .wait {
    width: 64px;
    height: 24px;
    margin-bottom: 4px;
  }
</style>
