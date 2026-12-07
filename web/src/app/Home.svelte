<script lang="ts">
  // Главная: герой цвета акцента со сроком, на него наезжает лист с главным действием, доступом (трафик, устройства,
  // ссылка), продлением, балансом и тонкими строками разделов. Выключенные владельцем разделы не показываются.
  import Async from '../lib/Async.svelte'
  import { ApiError } from '../lib/api'
  import { useT } from '../lib/context'
  import Skeleton from '../lib/Skeleton.svelte'
  import { haptic, openChat } from '../lib/telegram'
  import { money } from '../lib/texts'
  import { useApp } from './context'
  import HomeAccess from './HomeAccess.svelte'
  import HomeHero from './HomeHero.svelte'
  import RenewStrip from './RenewStrip.svelte'
  import Icon from './ui/Icon.svelte'
  import type { IconName } from './ui/icons'
  import LinkRow from './ui/LinkRow.svelte'
  import Rows from './ui/Rows.svelte'
  import Sheet from './ui/Sheet.svelte'
  import Wallet from './ui/Wallet.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const { ep, router, tg } = app

  // on говорит, включён ли раздел: выключенные владелец убрал, их строк и кнопок нет.
  const on = (m: { features: string[] }, f: string) => f === '' || m.features.includes(f)

  let busy = $state(false)
  let failure = $state('')

  async function startTrial() {
    busy = true
    failure = ''
    haptic(tg, 'light')
    try {
      await ep.trial()
      await me.refresh()
      haptic(tg, 'success')
      router.go('/connect')
    } catch (e) {
      haptic(tg, 'error')
      failure = e instanceof ApiError ? `${e.message} (${e.code})` : $t('app.offline')
    } finally {
      busy = false
    }
  }

  function go(to: string) {
    haptic(tg, 'light')
    router.go(to)
  }

  // Строки под листом: адрес, текст, значок и раздел, без которого строки нет. Остальное в «Ещё».
  const rows: [string, string, IconName, string][] = [
    ['/history', 'app.tile_history', 'history', 'balance'],
    ['/ref', 'app.tile_ref', 'ref', 'referrals'],
  ]
</script>

<Async view={$me} retry={() => me.reload()}>
  {#snippet loading()}<Skeleton kind="home" />{/snippet}
  {#snippet children(m)}
    {@const live = !!m.sub && m.sub.state !== 'expired'}
    <main class="home">
      <HomeHero me={m} />
      <Sheet overlap>
        <div class="actions">
          {#if m.sub && live}
            <button class="btn wide hero-btn" type="button" onclick={() => go('/connect')}>
              <Icon name="power" size={22} stroke={2.2} />{$t('app.home_connect')}
            </button>
          {:else if m.sub}
            <button class="btn wide hero-btn" type="button" onclick={() => go('/buy')}>{m.sub.trial ? $t('app.home_buy') : $t('app.home_renew')}</button>
          {:else}
            {#if m.trial_available && (!m.paid_trial || m.paid_trial.free_too)}
              <button class="btn wide hero-btn" type="button" disabled={busy} onclick={startTrial}>{$t('app.home_trial')}</button>
            {/if}
            {#if m.trial_available && m.paid_trial}
              <button class="btn wide" class:hero-btn={!m.paid_trial.free_too} class:soft={m.paid_trial.free_too} type="button" onclick={() => go('/trial')}>{$t('app.home_trial_paid', { price: money($t, m.paid_trial.price, m.lang) })}</button>
            {/if}
            {#if !m.trial_available}
              <button class="btn wide hero-btn" type="button" onclick={() => go('/buy')}>{$t('app.home_buy')}</button>
            {/if}
          {/if}
          {#if failure}<p class="error" role="alert">{failure}</p>{/if}
        </div>

        {#if m.sub && live}
          <HomeAccess sub={m.sub} showDevices={on(m, 'devices')} />
          <RenewStrip sub={m.sub} lang={m.lang} />
        {:else if !m.sub && m.trial_available}
          <RenewStrip sub={null} lang={m.lang} />
        {/if}

        {#if on(m, 'balance')}
          <Wallet balance={m.balance} lang={m.lang} />
        {/if}

        <Rows>
          {#each rows.filter(([, , , f]) => on(m, f)) as [to, key, icon] (to)}
            <LinkRow {icon} label={$t(key)} onclick={() => router.go(to)} />
          {/each}
          {#if m.bot_link && on(m, 'support')}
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
