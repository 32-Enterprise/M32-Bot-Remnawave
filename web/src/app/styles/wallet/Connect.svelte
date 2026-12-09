<script lang="ts">
  // Подключение «Кошелька»: устройство плитками, рукопожатие знака сервиса с приложением и три шага (установить,
  // добавить подписку кнопкой внизу, включить VPN в приложении). Запасной путь: ссылка и QR-код; другие
  // приложения строками, нажатие делает приложение главным. Переключателя VPN нет: он в самом приложении.
  import { untrack } from 'svelte'
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { haptic, openChat, openExternal } from '../../../lib/telegram'
  import type { AppView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { pickApp } from '../../model/connect'
  import { connectLoader } from '../../model/data'
  import { detectPlatform, PLATFORMS, type Platform } from '../../platform'
  import ConnectSteps from './ConnectSteps.svelte'
  import Empty from './Empty.svelte'
  import Head from './Head.svelte'
  import I from './I.svelte'
  import type { WIcon } from './icons'
  import QrCard from './QrCard.svelte'

  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const me = app.me
  const hasSub = $derived($me.status === 'ready' && !!$me.data.sub)
  const conn = connectLoader(app, untrack(() => hasSub))

  let platform = $state<Platform>(detectPlatform(win.navigator?.userAgent ?? ''))
  let chosen = $state('')
  const ICON: Record<Platform, WIcon> = { ios: 'iphone', android: 'android', desktop: 'laptop' }

  function choose(p: Platform) {
    haptic(tg, 'light')
    platform = p
  }
  function prefer(a: AppView) {
    haptic(tg, 'light')
    chosen = a.id
  }
  function add(a: AppView) {
    haptic(tg, 'light')
    openExternal(tg, win, a.open_url)
  }
</script>

<main class="w-screen w-page">
  <Head title={$t('app.connect_title')} hint={$t('app.wallet_connect_hint')} />
  {#if $me.status === 'ready' && !$me.data.sub}
    <Empty icon="plug" color="var(--w-sq-brand)" title={$t('app.connect_nosub')}>
      <button class="w-btn w-tap" type="button" onclick={() => router.go('/buy')}>{$t('app.home_buy')}</button>
    </Empty>
  {:else if $me.status === 'ready'}
    {@const m = $me.data}
    <Async view={$conn} retry={() => conn.reload()}>
      {#snippet loading()}
        <div class="plats" aria-hidden="true">{#each PLATFORMS as p (p)}<i class="w-sk plat"></i>{/each}</div>
        <i class="w-sk card" aria-hidden="true"></i>
      {/snippet}
      {#snippet children(c)}
        {#if !c.sub_url}
          <Empty icon="clock" color="var(--w-sq-orange)" title={$t('app.connect_pending')}>
            <button class="w-btn soft w-tap" type="button" onclick={() => conn.reload()}>{$t('app.connect_check')}</button>
          </Empty>
        {:else}
          {@const a = pickApp(c.apps, chosen, platform)}
          <div class="plats w-rise d1" role="radiogroup" aria-label={$t('app.connect_pick_platform')}>
            {#each PLATFORMS as p (p)}
              <button class="plat w-tap" class:on={platform === p} type="button" role="radio" aria-checked={platform === p} onclick={() => choose(p)}>
                <I name={ICON[p]} />{$t('app.platform_' + p)}
              </button>
            {/each}
          </div>
          {#if a}<ConnectSteps app={a} {platform} brand={m.app_name} />{/if}

          <h2 class="w-q">{$t('app.wallet_connect_fallback')}</h2>
          <QrCard url={c.sub_url} />

          {#if a && c.apps.length > 1}
            <h2 class="w-q">{$t('app.wallet_other_apps')}</h2>
            <section class="w-group">
              {#each c.apps.filter((x) => x.id !== a.id) as x (x.id)}
                <button class="w-row w-tap" type="button" onclick={() => prefer(x)}>
                  <span class="w-app sm" aria-hidden="true">{x.name.slice(0, 1)}</span>
                  <span class="w-t"><b>{x.name}</b>{#if !x.stores[platform]}<small>{$t('app.connect_no_store')}</small>{/if}</span>
                  <I name="chev" chev />
                </button>
              {/each}
            </section>
          {/if}
          {#if c.other}
            {@const other = c.other}
            <section class="w-group w-gap">
              <button class="w-row w-tap" type="button" onclick={() => openChat(tg, win, other.url)}>
                <span class="w-sq" style:--c="var(--w-sq-gray)"><I name="link" /></span>
                <span class="w-t"><b>{other.text}</b></span>
                <I name="ext" chev />
              </button>
            </section>
          {/if}
          {#if a}
            <div class="w-mainbar">
              <button class="w-btn w-tap" type="button" onclick={() => add(a)}><I name="plus" />{$t('app.wallet_connect_add', { app: a.name })}</button>
            </div>
          {/if}
        {/if}
      {/snippet}
    </Async>
  {/if}
</main>

<style>
  .plats {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
  }
  .plat {
    min-height: 72px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    padding: 8px 4px;
    border-radius: 20px;
    background: var(--w-card);
    box-shadow: inset 0 0 0 1px var(--w-edge);
    font-size: 13px;
    line-height: 16px;
    font-weight: 500;
    text-align: center;
  }
  .plat.on {
    background: var(--w-tint);
    color: var(--link-on-tone);
    box-shadow: inset 0 0 0 2px var(--accent);
  }
  i.plat {
    min-height: 72px;
    border-radius: 20px;
  }
  .card {
    height: 340px;
    margin-top: 16px;
    border-radius: 20px;
  }
</style>
