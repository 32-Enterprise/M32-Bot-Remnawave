<script lang="ts">
  // Колода главной: сзади карта баланса (видна верхней полосой и ведёт на пополнение), спереди карта подписки
  // со сроком, датой, трафиком и дорожкой остатка. Кончилась: та же карта заготовкой, без срока.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { MeResponse, SubView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import type { HomeKind } from '../../model/home'
  import { featureOn } from '../../model/sections'
  import Card from './Card.svelte'
  import Icon from './Icon.svelte'
  import SubCard from './SubCard.svelte'

  interface Props {
    me: MeResponse
    sub: SubView
    kind: HomeKind
  }
  let { me, sub, kind }: Props = $props()
  const t = useT()
  const { router } = useApp()

  const balance = $derived(featureOn(me.features, 'balance'))
</script>

<div class="deck" class:alone={!balance}>
  {#if balance}
    <Card material="graphite" class="back deal" label="{$t('app.home_balance')} {money($t, me.balance, me.lang)}" onclick={() => router.go('/topup')}>
      <span class="peek">
        <span>{$t('app.home_balance')}</span>
        <span class="go"><b class="num">{money($t, me.balance, me.lang)}</b><Icon name="chev" size={16} /></span>
      </span>
    </Card>
  {/if}
  <SubCard {sub} brand={me.app_name} lang={me.lang} ending={kind === 'ending'} class="front deal d1" />
</div>

<style>
  .deck {
    position: relative;
    padding-top: 54px;
  }
  .deck.alone {
    padding-top: 8px;
  }
  .deck :global(.plate.back) {
    position: absolute;
    top: 0;
    left: 10px;
    right: 10px;
    width: auto;
    height: 120px;
    aspect-ratio: auto;
  }
  .deck :global(.plate.back .cin) {
    grid-template-rows: 54px;
    padding: 0 16px 0 18px;
  }
  .deck :global(.plate.front) {
    box-shadow:
      inset 0 1px 0 rgb(255 255 255 / 0.24),
      inset 0 0 0 1px rgb(255 255 255 / 0.07),
      inset 0 -1px 0 rgb(0 0 0 / 0.22),
      0 -6px 14px -6px rgb(0 0 0 / 0.45),
      0 1px 2px rgb(0 0 0 / 0.24),
      0 28px 48px -20px var(--c-glow),
      0 40px 70px -36px rgb(0 0 0 / 0.55);
  }
  .peek {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 54px;
    color: var(--c-ink-2);
    font: 500 15px/20px var(--font);
  }
  .peek b {
    color: var(--c-ink);
    font: 600 17px/20px var(--font);
    letter-spacing: -0.01em;
  }
  .go {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    --i-w: 2;
  }
  .go :global(.i) {
    opacity: 0.6;
  }
</style>
