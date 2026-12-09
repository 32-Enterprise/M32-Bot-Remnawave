<script lang="ts">
  // Подключение вида «Карта»: устройство кнопками-чипами, карта подписки уходит в приложение, три шага, другое
  // приложение шторкой, ссылка и QR, если приложение не открылось, и нижняя кнопка «Добавить подписку».
  // Какое приложение предложить, решает model/connect.ts.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import Qr from '../../../lib/Qr.svelte'
  import { haptic, openChat, openExternal } from '../../../lib/telegram'
  import { useApp } from '../../context'
  import { pickApp } from '../../model/connect'
  import { Copier } from '../../model/copy.svelte'
  import { connectLoader } from '../../model/data'
  import { detectPlatform, PLATFORMS, type Platform } from '../../platform'
  import Bar from './Bar.svelte'
  import Block from './Block.svelte'
  import ConnectArt from './ConnectArt.svelte'
  import Icon from './Icon.svelte'
  import type { CardIcon } from './icons'
  import List from './List.svelte'
  import Page from './Page.svelte'
  import Row from './Row.svelte'
  import Sheet from './Sheet.svelte'

  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const me = app.me
  // Ссылка есть только у подписки: без неё не спрашиваем.
  const loader = connectLoader(app, true, { auto: false })
  let asked = false
  const clip = new Copier(win, tg, 'light')
  const ICON: Record<Platform, CardIcon> = { ios: 'phone', android: 'android', desktop: 'monitor' }

  // Сначала открыто устройство, с которого смотрят, как в других видах: кнопка «Добавить подписку» открывает
  // приложение здесь же. Телефон с компьютера подключают QR-кодом или выбором устройства.
  let platform = $state<Platform>(detectPlatform(win.navigator?.userAgent ?? ''))
  let chosen = $state('')
  let sheet = $state<'' | 'apps' | 'qr'>('')
  const m = $derived($me.status === 'ready' ? $me.data : null)
  const c = $derived($loader.status === 'ready' ? $loader.data : null)
  const a = $derived(c ? pickApp(c.apps, chosen, platform) : undefined)
  $effect(() => {
    if (m?.sub && !asked) {
      asked = true
      void loader.reload()
    }
  })

  function add(url: string) {
    haptic(tg, 'light')
    openExternal(tg, win, url)
  }
</script>

<Page title={$t('app.card_connect_title')} back flow scene="calm">
  {#snippet lead()}{$t('app.card_connect_lead')}{/snippet}
  {#if m && !m.sub}
    <p class="note rise d2">{$t('app.connect_nosub')}</p>
  {:else}
    <Async view={$loader} retry={() => loader.reload()}>
      {#snippet children(data)}
        {#if !data.sub_url}
          <p class="note rise d2" role="status">{$t('app.connect_pending')}</p>
        {:else}
          <div class="chips rise d2" role="radiogroup" aria-label={$t('app.connect_step_1')}>
            {#each PLATFORMS as p (p)}
              <button class="chip" class:on={platform === p} type="button" role="radio" aria-checked={platform === p} onclick={() => (platform = p)}>
                <Icon name={ICON[p]} size={18} />{$t('app.platform_' + p)}
              </button>
            {/each}
          </div>
          {#if a && m}<ConnectArt brand={m.app_name} app={a.name} />{/if}
          {#if a}
            <Block class="d4">
              <List>
                <Row step={1} title={$t('app.card_install', { app: a.name })} sub={a.stores[platform] ? $t('app.card_install_hint') : $t('app.connect_no_store')}>
                  {#snippet right()}
                    {#if a.stores[platform]}
                      <button class="btn soft sm" type="button" onclick={() => openExternal(tg, win, a.stores[platform] ?? '')}><Icon name="download" size={20} />{$t('app.connect_store')}</button>
                    {:else}
                      <span></span>
                    {/if}
                  {/snippet}
                </Row>
                <Row step={2} title={$t('app.card_step_add')} sub={$t('app.card_add_hint', { app: a.name })} />
                <Row step={3} title={$t('app.card_turn_on', { app: a.name })} sub={$t('app.card_turn_on_hint', { app: a.name })} />
              </List>
              {#if data.apps.length > 1 || data.other}
                <div class="other">
                  <List>
                    {#if data.apps.length > 1}
                      <Row icon="grid" title={$t('app.card_other_app')} sub={data.apps.filter((x) => x.id !== a.id).map((x) => x.name).join(', ')} chev onclick={() => (sheet = 'apps')} />
                    {/if}
                    {#if data.other}
                      {@const other = data.other}
                      <Row icon="link" title={other.text} chev onclick={() => openChat(tg, win, other.url)} />
                    {/if}
                  </List>
                </div>
              {/if}
            </Block>
            <Block title={$t('app.card_not_opened', { app: a.name })} class="d5">
              <div class="pair">
                <button class="tile" type="button" onclick={() => clip.copy(data.sub_url)}>
                  <span class="ico"><Icon name={clip.copied ? 'check' : 'copy'} /></span>
                  <span class="t">{clip.copied ? $t('app.connect_copied') : $t('app.card_link_tile')}</span>
                  <span class="s">{$t('app.card_link_tile_hint')}</span>
                </button>
                <button class="tile" type="button" onclick={() => (sheet = 'qr')}>
                  <span class="ico"><Icon name="qr" /></span>
                  <span class="t">{$t('app.card_qr_tile')}</span>
                  <span class="s">{$t('app.card_qr_tile_hint')}</span>
                </button>
              </div>
            </Block>
          {/if}
        {/if}
      {/snippet}
    </Async>
  {/if}
</Page>

<Bar>
  {#if m && !m.sub}
    <button class="btn wide" type="button" onclick={() => router.go('/buy')}>{$t('app.home_buy')}</button>
  {:else if c && !c.sub_url}
    <button class="btn wide soft" type="button" onclick={() => loader.reload()}>{$t('app.connect_check')}</button>
  {:else}
    <button class="btn wide" type="button" disabled={!a} onclick={() => a && add(a.open_url)}><Icon name="plus" />{a ? $t('app.connect_add', { app: a.name }) : ''}</button>
  {/if}
</Bar>

{#if sheet === 'apps' && c}
  <Sheet label={$t('app.connect_step_2')} onclose={() => (sheet = '')}>
    <h2 class="sh">{$t('app.connect_pick_app')}</h2>
    <List role="radiogroup" label={$t('app.connect_step_2')}>
      {#each c.apps as x (x.id)}
        <Row icon="grid" title={x.name} sub={x.stores[platform] ? '' : $t('app.connect_no_store')} radio checked={a?.id === x.id} onclick={() => ((chosen = x.id), (sheet = ''))} />
      {/each}
    </List>
  </Sheet>
{:else if sheet === 'qr' && c}
  <Sheet label={$t('app.card_qr_tile')} onclose={() => (sheet = '')}>
    <div class="qr"><Qr value={c.sub_url} label={$t('app.connect_qr_label')} /></div>
    <p class="sp">{$t('app.connect_qr_hint')}</p>
  </Sheet>
{/if}

<style>
  .note {
    margin-top: 16px;
    color: var(--hint);
    font: 400 15px/20px var(--font);
  }
  /* Чипы поровну делят ширину ряда и не уезжают за край; длинная подпись переносит ряд на вторую строку. */
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 24px;
  }
  .chip {
    flex: 1 0 0;
    min-width: max-content;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    height: 44px;
    padding: 0 10px 0 8px;
    white-space: nowrap;
    border: 0;
    border-radius: 22px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
    color: var(--text);
    font: 500 15px/1 var(--font);
    cursor: pointer;
    touch-action: manipulation;
    transition:
      transform 0.14s var(--ease),
      background-color 0.2s;
  }
  .chip:active {
    transform: scale(0.96);
  }
  .chip.on {
    background: var(--text);
    color: var(--bg);
    box-shadow: none;
  }
  :global(.c-row) .sm {
    gap: 6px;
    min-height: 44px;
    padding: 0 16px;
    border-radius: 22px;
    font-size: 15px;
  }
  .other {
    margin-top: 8px;
  }
  .pair {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .tile {
    display: grid;
    align-content: start;
    gap: 2px;
    min-height: 132px;
    padding: 16px;
    border: 0;
    border-radius: 20px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
    transition: transform 0.14s var(--ease);
  }
  .tile:active {
    transform: scale(0.97);
  }
  .tile .ico {
    display: grid;
    place-items: center;
    width: 40px;
    height: 40px;
    margin-bottom: 12px;
    border-radius: 50%;
    background: var(--surface-2);
  }
  .tile .t {
    font: 500 16px/20px var(--font);
  }
  .tile .s {
    color: var(--hint);
    font: 400 13px/18px var(--font);
    text-wrap: balance;
  }
  .sh {
    margin: 0 0 12px;
    font: 600 20px/26px var(--font);
    letter-spacing: -0.02em;
    text-wrap: balance;
  }
  .qr {
    width: min(260px, 70vw);
    margin: 8px auto 0;
    padding: 12px;
    border-radius: 20px;
    background: #fff;
  }
  .sp {
    max-width: 300px;
    margin: 16px auto 0;
    color: var(--hint);
    font: 400 15px/20px var(--font);
    text-align: center;
    text-wrap: balance;
  }
</style>
