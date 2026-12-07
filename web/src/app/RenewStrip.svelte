<script lang="ts">
  // Полоса «Продлить» с ценой: тариф абонента и цена его короткого срока. Без подписки и у пробного «Купить» и цена
  // «от» самого дешёвого срока. Цены идут из /tariffs; пока их нет или запрос не прошёл, полоса без цены.
  import { useT } from '../lib/context'
  import { money } from '../lib/texts'
  import type { SubView, TariffView } from '../lib/types.gen'
  import { createLoader } from '../lib/view'
  import { useApp } from './context'
  import { renewNote, renewOffer } from './model/renew'
  import Icon from './ui/Icon.svelte'

  interface Props {
    sub: SubView | null
    lang: string
  }
  let { sub, lang }: Props = $props()
  const t = useT()
  const { ep, router } = useApp()
  const tariffs = createLoader(() => ep.tariffs())

  const list = $derived<TariffView[]>($tariffs.status === 'ready' ? $tariffs.data.tariffs : [])
  const offer = $derived(renewOffer(sub, list))
  const price = $derived(offer.period ? (offer.from ? $t('app.home_price_from', { price: money($t, offer.period.price, lang) }) : money($t, offer.period.price, lang)) : '')
  const note = $derived(renewNote(offer, sub, $t))
</script>

<button class="strip" type="button" onclick={() => router.go(offer.to)}>
  <span class="what">
    <b>{offer.buying ? $t('app.home_buy') : $t('app.home_renew')}</b>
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
