<script lang="ts">
  // Полоса «Продлить» с ценой: тариф абонента и цена его короткого срока. Без подписки и у пробного «Купить» и цена
  // «от» самого дешёвого срока. Цены идут из /tariffs; пока их нет или запрос не прошёл, полоса без цены.
  import { useT } from '../lib/context'
  import { money } from '../lib/texts'
  import type { PeriodView, SubView, TariffView } from '../lib/types.gen'
  import { createLoader } from '../lib/view'
  import { useApp } from './context'
  import Icon from './ui/Icon.svelte'

  interface Props {
    sub: SubView | null
    lang: string
  }
  let { sub, lang }: Props = $props()
  const t = useT()
  const { ep, router } = useApp()
  const tariffs = createLoader(() => ep.tariffs())

  const cheapest = (ps: PeriodView[]) => ps.reduce<PeriodView | null>((a, p) => (a && a.price <= p.price ? a : p), null)
  const shortest = (ps: PeriodView[]) => ps.reduce<PeriodView | null>((a, p) => (a && a.days <= p.days ? a : p), null)

  const list = $derived<TariffView[]>($tariffs.status === 'ready' ? $tariffs.data.tariffs : [])
  const buying = $derived(!sub || sub.trial)
  const own = $derived(buying ? undefined : list.find((x) => x.id === sub?.tariff_id))
  const period = $derived(own ? shortest(own.periods) : cheapest(list.flatMap((x) => x.periods)))
  const price = $derived(period ? (own ? money($t, period.price, lang) : $t('app.home_price_from', { price: money($t, period.price, lang) })) : '')
  const note = $derived(own && period ? `${own.name} · ${$t('app.buy_days', { days: period.days })}` : !sub ? $t('app.home_plans') : sub.trial ? $t('app.home_buy_hint') : sub.tariff)
</script>

<button class="strip" type="button" onclick={() => router.go(own ? `/buy/${own.id}` : '/buy')}>
  <span class="what">
    <b>{buying ? $t('app.home_buy') : $t('app.home_renew')}</b>
    {#if note}<span class="note">{note}</span>{/if}
  </span>
  {#if price}<span class="price num">{price}</span>{/if}
  <span class="go"><Icon name="chevron" size={18} stroke={2.2} /></span>
</button>

<style>
  .strip {
    appearance: none;
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 68px;
    padding: 12px 12px 12px 18px;
    border: 0;
    border-radius: 18px;
    background: transparent;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
    box-shadow: inset 0 0 0 2px var(--accent);
    touch-action: manipulation;
  }
  .what {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  b {
    font-size: 17px;
    font-weight: 700;
  }
  .note {
    overflow: hidden;
    color: var(--hint);
    font-size: 14px;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .price {
    color: var(--link);
    font-size: 20px;
    font-weight: 750;
    letter-spacing: -0.02em;
    white-space: nowrap;
  }
  .go {
    color: var(--link);
  }
  .strip:active {
    background: var(--surface-2);
  }
  .strip:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
