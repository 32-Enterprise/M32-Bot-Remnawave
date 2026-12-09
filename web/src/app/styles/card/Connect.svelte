<script lang="ts">
  // Подключение вида «Карта»: устройство словами в строку, карта подписки уходит в приложение, три шага номерами
  // на полях, другое приложение шторкой, своя ссылка владельца (connect.other), ссылка и QR двумя колонками, если
  // приложение не открылось, и нижняя кнопка «Добавить подписку». Какое приложение предложить, решает model/connect.ts.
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
  import List from './List.svelte'
  import Page from './Page.svelte'
  import Row from './Row.svelte'
  import Seg from './Seg.svelte'
  import Sheet from './Sheet.svelte'

  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const me = app.me
  // Ссылка есть только у подписки: без неё не спрашиваем.
  const loader = connectLoader(app, true, { auto: false })
  let asked = false
  const clip = new Copier(win, tg, 'light')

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

<Page title={$t('app.card_connect_title')} back flow>
  {#if m && !m.sub}
    <p class="note rise d2">{$t('app.connect_nosub')}</p>
  {:else}
    <Async view={$loader} retry={() => loader.reload()}>
      {#snippet children(data)}
        {#if !data.sub_url}
          <p class="note rise d2" role="status">{$t('app.connect_pending')}</p>
        {:else}
          <Seg kind="radio" class="rise d1" items={PLATFORMS.map((p) => ({ key: p, text: $t('app.platform_' + p) }))} value={platform} label={$t('app.connect_step_1')} onpick={(k) => (platform = k as Platform)} />
          {#if a && m}<ConnectArt brand={m.app_name} app={a.name} />{/if}
          {#if a}
            {@const store = a.stores[platform]}
            <ol class="list steps rise d4">
              <li>
                <span class="no num">1</span>
                <span class="st"><b>{$t('app.card_install', { app: a.name })}</b>{#if !store}<small>{$t('app.connect_no_store')}</small>{/if}</span>
                {#if store}<button class="get" type="button" onclick={() => openExternal(tg, win, store)}><Icon name="download" size={18} />{$t('app.connect_store')}</button>{/if}
              </li>
              <li>
                <span class="no num">2</span>
                <span class="st"><b>{$t('app.card_step_add')}</b><small>{$t('app.card_add_hint', { app: a.name })}</small></span>
              </li>
              <li>
                <span class="no num">3</span>
                <span class="st"><b>{$t('app.card_turn_on', { app: a.name })}</b></span>
              </li>
            </ol>
            {#if data.apps.length > 1}
              <button class="alt rise d4" type="button" onclick={() => (sheet = 'apps')}>
                {$t('app.card_other_app')}<small>{data.apps.filter((x) => x.id !== a.id).map((x) => x.name).join(', ')}</small>
              </button>
            {/if}
            {#if data.other}
              {@const other = data.other}
              <button class="alt rise d4" type="button" onclick={() => openChat(tg, win, other.url)}>{other.text}</button>
            {/if}
            <Block title={$t('app.card_not_opened', { app: a.name })} class="d5">
              <div class="pair">
                <button type="button" onclick={() => clip.copy(data.sub_url)}>
                  <b>{clip.copied ? $t('app.connect_copied') : $t('app.card_link_tile')}</b>
                  <small>{$t('app.card_link_tile_hint')}</small>
                </button>
                <button type="button" onclick={() => (sheet = 'qr')}>
                  <b>{$t('app.card_qr_tile')}</b>
                  <small>{$t('app.card_qr_tile_hint')}</small>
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
        <Row title={x.name} sub={x.stores[platform] ? '' : $t('app.connect_no_store')} radio checked={a?.id === x.id} onclick={() => ((chosen = x.id), (sheet = ''))} />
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
  /* Шаги: номер на полях, текст ровной колонкой, между шагами волосяная линия. */
  .steps {
    margin: 28px 0 0;
    padding: 0;
    list-style: none;
  }
  .steps li {
    display: grid;
    grid-template-columns: 28px minmax(0, 1fr) auto;
    align-items: start;
    gap: 12px;
    padding: 16px 0;
  }
  .steps li + li {
    box-shadow: inset 0 1px 0 var(--hair);
  }
  .no {
    color: var(--hint);
    font: 600 20px/22px var(--font);
  }
  .st b {
    display: block;
    font: 500 16px/22px var(--font);
    letter-spacing: -0.01em;
  }
  .st small,
  .alt small {
    display: block;
    margin-top: 2px;
    color: var(--hint);
    font: 400 14px/19px var(--font);
  }
  .get {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    align-self: center;
    min-height: 40px;
    margin: -9px 0;
    padding: 0 14px 0 12px;
    border: 0;
    border-radius: 12px;
    background: var(--surface-2);
    color: var(--text);
    font: 500 15px/1 var(--font);
    cursor: pointer;
    touch-action: manipulation;
    transition: transform 0.14s var(--ease);
  }
  .get:active {
    transform: scale(0.96);
  }
  .alt {
    display: block;
    width: 100%;
    margin-top: 4px;
    padding: 12px 0 12px 40px;
    border: 0;
    box-shadow: inset 0 1px 0 var(--hair);
    background: none;
    color: var(--link);
    font: 500 16px/22px var(--font);
    text-align: left;
    cursor: pointer;
  }
  .alt + .alt {
    margin-top: 0;
  }
  /* Ссылка и QR двумя колонками через волосяную линию. */
  .pair {
    display: grid;
    grid-template-columns: 1fr 1fr;
    margin-top: 8px;
    box-shadow: inset 0 1px 0 var(--hair);
  }
  .pair button {
    display: block;
    min-height: 72px;
    padding: 14px 12px 4px 0;
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .pair button + button {
    padding-left: 16px;
    box-shadow: inset 1px 0 0 var(--hair);
  }
  .pair button:active,
  .alt:active {
    opacity: 0.6;
  }
  .pair b {
    display: block;
    font: 500 16px/22px var(--font);
  }
  .pair small {
    display: block;
    margin-top: 2px;
    color: var(--hint);
    font: 400 14px/19px var(--font);
    text-wrap: pretty;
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
