<script lang="ts">
  // Карта подписки: название и знак бренда, тариф, дни крупно и дата, трафик и дорожка остатка. Кончилась: та же
  // карта заготовкой, без срока. Её кладут колода на главной и экран подписки.
  import { useT } from '../../../lib/context'
  import { plural, traffic } from '../../../lib/texts'
  import type { SubView } from '../../../lib/types.gen'
  import { isLive, termShare, untilOf } from '../../model/home'
  import Card from './Card.svelte'
  import { around, dayMonth, MARK } from './format'
  import Mark from './Mark.svelte'

  interface Props {
    sub: SubView
    brand: string
    lang: string
    ending?: boolean
    class?: string
  }
  let { sub, brand, lang, ending = false, class: cls = '' }: Props = $props()
  const t = useT()
  const live = $derived(isLive(sub))
  const tier = $derived(sub.trial ? $t('app.sub_trial') : sub.tariff || $t('app.sub_imported'))
  const date = $derived(dayMonth(live ? untilOf(sub) : sub.expires_at, lang))
  const line = $derived(around($t(live ? 'app.home_until' : 'app.home_ended', { date: MARK })))
</script>

<Card material={live ? 'brand' : 'blank'} seed={3} class={cls} tone={ending ? 'warn' : ''} term={live ? termShare(sub.days_left) : undefined} shine>
  <span class="top">
    <Mark brand={brand} />
    <span class="brand">{brand}</span>
    <span class="tier">{tier}</span>
  </span>
  <span></span>
  <span class="foot">
    <span>
      {#if live}
        <span class="days num">{sub.days_left}<small>{plural(sub.days_left, $t('app.days_forms').split('|'))}</small></span>
      {:else}
        <span class="word">{$t('app.home_status_expired')}</span>
      {/if}
      <span class="until">{line[0]}<b>{date}</b>{line[1]}</span>
    </span>
    {#if live}<span class="note">{$t('app.sub_traffic')}<b>{traffic($t, sub.traffic_bytes)}</b></span>{/if}
  </span>
</Card>
