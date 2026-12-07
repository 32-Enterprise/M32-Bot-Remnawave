<script lang="ts">
  // Главная «Кошелька»: сцена бренда со сроком и действиями, на неё наезжает лист с блоками. С подпиской:
  // друзья, плитки устройств и баланса, тариф и ссылка, последние операции. Без подписки: что даёт подписка,
  // тарифы, промокод и вопрос. Выключенные владельцем разделы не показываются. Что показать, решает модель главной.
  import Async from '../../../lib/Async.svelte'
  import type { TariffView } from '../../../lib/types.gen'
  import { createLoader } from '../../../lib/view'
  import { useApp } from '../../context'
  import { isLive } from '../../model/home'
  import { renewOffer } from '../../model/renew'
  import { featureOn } from '../../model/sections'
  import HomeOps from './HomeOps.svelte'
  import HomeSkeleton from './HomeSkeleton.svelte'
  import NoneSheet from './NoneSheet.svelte'
  import PlanGroup from './PlanGroup.svelte'
  import RefRow from './RefRow.svelte'
  import Scene from './Scene.svelte'
  import Tiles from './Tiles.svelte'
  import './tokens.css'
  import './parts.css'
  import './controls.css'
  import './shell.css'

  const app = useApp()
  const { ep } = app
  const me = app.me
  const tariffs = createLoader(() => ep.tariffs())
  const list = $derived<TariffView[]>($tariffs.status === 'ready' ? $tariffs.data.tariffs : [])
</script>

<Async view={$me} retry={() => me.reload()}>
  {#snippet loading()}<HomeSkeleton />{/snippet}
  {#snippet children(m)}
    {@const offer = renewOffer(m.sub, list)}
    {@const live = isLive(m.sub)}
    {@const balance = featureOn(m.features, 'balance')}
    <div class="w-screen home">
      <Scene me={m} renewTo={offer.to} />
      <main class="sheet">
        {#if m.sub}
          {#if featureOn(m.features, 'referrals')}<RefRow lang={m.lang} />{/if}
          {#if balance || (live && featureOn(m.features, 'devices'))}
            <Tiles me={m} devices={live && featureOn(m.features, 'devices')} {balance} period={offer.own ? offer.period : null} />
          {/if}
          <PlanGroup sub={m.sub} {offer} tariffs={list} lang={m.lang} link={live} />
        {:else}
          <NoneSheet me={m} tariffs={list} />
        {/if}
        {#if balance}<HomeOps lang={m.lang} />{/if}
      </main>
    </div>
  {/snippet}
</Async>

<style>
  /* Лист наезжает на сцену скруглением, глубину даёт разница тонов. */
  .sheet {
    position: relative;
    margin-top: -28px;
    padding: 20px max(16px, var(--safe-right)) calc(var(--w-tabs) + var(--safe-bottom) + 24px) max(16px, var(--safe-left));
    border-radius: 28px 28px 0 0;
    background: var(--bg);
    animation: sheet 600ms var(--w-ease) 100ms both;
  }
  @keyframes sheet {
    from {
      transform: translateY(28px);
    }
  }
</style>
