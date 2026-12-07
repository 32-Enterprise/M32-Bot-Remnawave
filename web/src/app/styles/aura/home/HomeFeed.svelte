<script lang="ts">
  // Низ главной: одна строка-предложение «Пригласить друзей» и последние операции по балансу со ссылкой «Все».
  // Операции догружаются отдельно и появляются, только если они есть. Выключенного раздела нет.
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { HistoryItem, MeResponse } from '../../../../lib/types.gen'
  import { createLoader } from '../../../../lib/view'
  import { useApp } from '../../../context'
  import { featureOn } from '../../../model/sections'
  import Icon from '../ui/Icon.svelte'
  import type { AuraIcon } from '../ui/icons'
  import { dayMonth } from '../view'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()
  const { ep, router } = useApp()

  const ref = $derived(featureOn(me.features, 'referrals'))
  const balance = $derived(featureOn(me.features, 'balance'))
  const history = createLoader(() => (featureOn(me.features, 'balance') ? ep.history() : Promise.resolve({ items: [] })))
  const items = $derived($history.status === 'ready' ? $history.data.items.slice(0, 3) : [])

  const ICON: Record<string, AuraIcon> = { topup: 'in', buy: 'renew', promo: 'ticket', referral: 'users', refund: 'wallet', import: 'history' }
  const sum = (it: HistoryItem) => (it.amount > 0 ? '+' : '−') + money($t, Math.abs(it.amount), me.lang)
</script>

{#if ref}
  <button class="au-group au-row offer au-press" type="button" onclick={() => router.go('/ref')}>
    <span class="au-ico acc"><Icon name="users" /></span>
    <span class="txt"><span class="t">{$t('app.tile_ref')}</span><span class="s">{$t('app.aura_ref_hint')}</span></span>
    <span class="au-chev"><Icon name="chev" size={18} stroke={2} /></span>
  </button>
{/if}

{#if items.length > 0}
  <h2 class="au-sec">{$t('app.aura_ops')}<button type="button" onclick={() => router.go('/history')}>{$t('app.aura_all')}</button></h2>
  <ul class="au-group">
    {#each items as it, i (i)}
      <li class="au-row">
        <span class="au-ico"><Icon name={ICON[it.reason] ?? 'info'} size={20} /></span>
        <span class="txt"><span class="t">{$t('app.reason_' + it.reason)}</span><span class="s">{dayMonth(it.created_at, me.lang)}</span></span>
        <span class="end"><span class="t" class:plus={it.amount > 0}>{sum(it)}</span></span>
      </li>
    {/each}
  </ul>
{/if}

<style>
  .offer {
    margin-top: 8px;
  }
</style>
