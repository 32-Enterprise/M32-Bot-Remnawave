<script lang="ts">
  // Строка движения по балансу: значок причины, причина, дата словами, сумма со знаком.
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { HistoryItem } from '../../../../lib/types.gen'
  import { dayMonth } from '../view'
  import Icon from './Icon.svelte'
  import type { AuraIcon } from './icons'

  interface Props {
    item: HistoryItem
    lang: string
  }
  let { item, lang }: Props = $props()
  const t = useT()
  const ICON: Record<string, AuraIcon> = { topup: 'in', buy: 'renew', promo: 'ticket', referral: 'users', refund: 'wallet', import: 'history' }
</script>

<li class="au-row">
  <span class="au-ico"><Icon name={ICON[item.reason] ?? 'info'} size={20} /></span>
  <span class="txt"><span class="t">{$t('app.reason_' + item.reason)}</span><span class="s">{dayMonth(item.created_at, lang)}</span></span>
  <span class="end"><span class="t" class:plus={item.amount > 0}>{item.amount > 0 ? '+' : '−'}{money($t, Math.abs(item.amount), lang)}</span></span>
</li>
