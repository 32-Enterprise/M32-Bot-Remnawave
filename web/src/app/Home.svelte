<script lang="ts">
  // Главная: герой цвета акцента со сроком, на него наезжает лист с главным действием, доступом (трафик, устройства,
  // ссылка), продлением, балансом и тонкими строками разделов. Выключенные владельцем разделы не показываются.
  // Что показать и какое действие главное, решает model/home.ts.
  import Async from '../lib/Async.svelte'
  import { useT } from '../lib/context'
  import Skeleton from '../lib/Skeleton.svelte'
  import { haptic, openChat } from '../lib/telegram'
  import { money } from '../lib/texts'
  import { useApp } from './context'
  import HomeAccess from './HomeAccess.svelte'
  import HomeHero from './HomeHero.svelte'
  import { homeActions, homeBlocks, type HomeAction } from './model/home'
  import { featureOn, HOME_ROWS, supportOn, visibleSections } from './model/sections'
  import { FreeTrial } from './model/trial.svelte'
  import RenewStrip from './RenewStrip.svelte'
  import Icon from './ui/Icon.svelte'
  import LinkRow from './ui/LinkRow.svelte'
  import Rows from './ui/Rows.svelte'
  import Sheet from './ui/Sheet.svelte'
  import Wallet from './ui/Wallet.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const { router, tg } = app
  const trial = new FreeTrial({ ...app, t })

  function act(a: HomeAction) {
    if (a.kind === 'trial') return void trial.start()
    haptic(tg, 'light')
    router.go(a.to)
  }
</script>

<Async view={$me} retry={() => me.reload()}>
  {#snippet loading()}<Skeleton kind="home" />{/snippet}
  {#snippet children(m)}
    {@const blocks = homeBlocks(m)}
    <main class="home">
      <HomeHero me={m} />
      <Sheet overlap>
        <div class="actions">
          {#each homeActions(m) as a (a.kind)}
            <button class="btn wide" class:hero-btn={a.main} class:soft={!a.main} type="button" disabled={a.kind === 'trial' && trial.busy} onclick={() => act(a)}>
              {#if a.kind === 'connect'}<Icon name="power" size={22} stroke={2.2} />{/if}{a.price === undefined ? $t(a.key) : $t(a.key, { price: money($t, a.price, m.lang) })}
            </button>
          {/each}
          {#if trial.failure}<p class="error" role="alert">{trial.failure}</p>{/if}
        </div>

        {#if blocks.access && m.sub}
          <HomeAccess sub={m.sub} showDevices={featureOn(m.features, 'devices')} />
        {/if}
        {#if blocks.renew}
          <RenewStrip sub={m.sub} lang={m.lang} />
        {/if}

        {#if featureOn(m.features, 'balance')}
          <Wallet balance={m.balance} lang={m.lang} />
        {/if}

        <Rows>
          {#each visibleSections(HOME_ROWS, m.features) as s (s.to)}
            <LinkRow icon={s.icon} label={$t(s.key)} onclick={() => router.go(s.to)} />
          {/each}
          {#if supportOn(m)}
            <LinkRow icon="support" label={$t('app.tile_support')} onclick={() => openChat(app.tg, app.win, m.bot_link)} />
          {/if}
        </Rows>
      </Sheet>
    </main>
  {/snippet}
</Async>

<style>
  .home {
    display: flex;
    flex-direction: column;
    min-height: 100dvh;
    max-width: var(--app-width);
    margin: 0 auto;
    padding-bottom: calc(var(--tabbar-h) + var(--safe-bottom));
    background: var(--surface);
  }
  .actions {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .hero-btn {
    min-height: 58px;
    border-radius: 16px;
    font-size: 17px;
    letter-spacing: -0.01em;
  }
</style>
