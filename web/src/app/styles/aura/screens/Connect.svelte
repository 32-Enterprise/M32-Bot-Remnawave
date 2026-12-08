<script lang="ts">
  // Подключение: устройство переключателем, ниже три шага, без которых не подключиться (поставить приложение,
  // добавить подписку, включить VPN в приложении). Если кнопка не сработала: ссылка, QR-код шторкой, другое приложение
  // и своя ссылка владельца (connect.other).
  import { untrack } from 'svelte'
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { haptic, openChat, openExternal } from '../../../../lib/telegram'
  import { useApp } from '../../../context'
  import { pickApp } from '../../../model/connect'
  import { Copier } from '../../../model/copy.svelte'
  import { connectLoader } from '../../../model/data'
  import { detectPlatform, PLATFORMS, type Platform } from '../../../platform'
  import QrSheet from '../connect/QrSheet.svelte'
  import Icon from '../ui/Icon.svelte'
  import Page from '../ui/Page.svelte'
  import Sheet from '../ui/Sheet.svelte'

  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const me = app.me
  // Ссылка есть только у подписки: без неё не спрашиваем.
  const hasSub = $derived($me.status === 'ready' && !!$me.data.sub)
  const loader = connectLoader(app, untrack(() => hasSub))
  const clip = new Copier(win, tg, 'light')

  let platform = $state<Platform>(detectPlatform(win.navigator?.userAgent ?? ''))
  let chosen = $state('')
  let open = $state<'' | 'qr' | 'apps'>('')
  const m = $derived($me.status === 'ready' ? $me.data : null)

  function add(url: string) {
    haptic(tg, 'light')
    openExternal(tg, win, url)
  }
</script>

<Page title={$t('app.connect_title')}>
  {#if m && !m.sub}
    <p class="au-note">{$t('app.connect_nosub')}</p>
    <button class="btn wide gap" type="button" onclick={() => router.go('/buy')}>{$t('app.home_buy')}</button>
  {:else}
    <Async view={$loader} retry={() => loader.reload()}>
      {#snippet children(c)}
        {#if !c.sub_url}
          <p class="au-note">{$t('app.connect_pending')}</p>
          <button class="btn wide soft gap" type="button" onclick={() => loader.reload()}>{$t('app.connect_check')}</button>
        {:else}
          {@const a = pickApp(c.apps, chosen, platform)}
          <div class="seg au-rise au-d1" role="radiogroup" aria-label={$t('app.aura_device')}>
            {#each PLATFORMS as p (p)}
              <button class="plat" class:on={platform === p} type="button" role="radio" aria-checked={platform === p} onclick={() => (platform = p)}>{$t('app.platform_' + p)}</button>
            {/each}
          </div>
          {#if a}
            <ol class="steps au-rise au-d2">
              <li class="step">
                <span class="n">1</span>
                <div class="body row">
                  <h3>{$t('app.aura_get_app', { app: a.name })}</h3>
                  {#if a.stores[platform]}
                    <button class="btn soft au-sm" type="button" onclick={() => openExternal(tg, win, a.stores[platform] ?? '')}>{$t('app.connect_store')}</button>
                  {:else}
                    <p>{$t('app.connect_no_store')}</p>
                  {/if}
                </div>
              </li>
              <li class="step">
                <span class="n">2</span>
                <div class="body">
                  <h3>{$t('app.aura_step_add')}</h3>
                  <p>{$t('app.aura_add_hint', { app: a.name, name: m?.app_name ?? '' })}</p>
                  <button class="btn wide" type="button" onclick={() => add(a.open_url)}>{$t('app.connect_add', { app: a.name })}</button>
                </div>
              </li>
              <li class="step">
                <span class="n">3</span>
                <div class="body">
                  <h3>{$t('app.aura_turn_on', { app: a.name })}</h3>
                  <p>{$t('app.aura_turn_on_hint', { app: a.name })}</p>
                </div>
              </li>
            </ol>
          {/if}
          <h2 class="au-sec small">{$t('app.aura_if_failed')}</h2>
          <div class="au-group compact au-rise au-d3">
            <button class="au-row link copy" type="button" onclick={() => clip.copy(c.sub_url)}>
              <span class="txt"><span class="t">{clip.copied ? $t('app.connect_copied') : $t('app.connect_copy')}</span></span>
              {#if clip.copied}<Icon name="check" size={20} stroke={2} />{/if}
            </button>
            <button class="au-row link qr" type="button" onclick={() => (open = 'qr')}>
              <span class="txt"><span class="t">{$t('app.aura_show_qr')}</span></span>
            </button>
            {#if c.apps.length > 1}
              <button class="au-row other" type="button" onclick={() => (open = 'apps')}>
                <span class="txt"><span class="t">{$t('app.aura_other_app')}</span></span>
                <span class="val">{c.apps.filter((x) => x.id !== a?.id).map((x) => x.name).join(', ')}</span>
                <span class="au-chev"><Icon name="chev" size={18} stroke={2} /></span>
              </button>
            {/if}
            {#if c.other}
              {@const other = c.other}
              <button class="au-row" type="button" onclick={() => openChat(tg, win, other.url)}>
                <span class="txt"><span class="t">{other.text}</span></span>
                <span class="au-chev"><Icon name="ext" size={18} stroke={2} /></span>
              </button>
            {/if}
          </div>
          {#if open === 'qr'}
            <QrSheet url={c.sub_url} onclose={() => (open = '')} />
          {:else if open === 'apps'}
            <Sheet label={$t('app.aura_other_app')} onclose={() => (open = '')}>
              <h2 class="sheet-t">{$t('app.aura_other_app')}</h2>
              <div class="au-group compact apps" role="radiogroup" aria-label={$t('app.aura_other_app')}>
                {#each c.apps as x (x.id)}
                  <button class="au-row" type="button" role="radio" aria-checked={x.id === a?.id} onclick={() => ((chosen = x.id), (open = ''))}>
                    <span class="txt"><span class="t">{x.name}</span>{#if !x.stores[platform]}<span class="s">{$t('app.connect_no_store')}</span>{/if}</span>
                    {#if x.id === a?.id}<Icon name="check" size={20} stroke={2} />{/if}
                  </button>
                {/each}
              </div>
            </Sheet>
          {/if}
        {/if}
      {/snippet}
    </Async>
  {/if}
</Page>

<style>
  .gap {
    margin-top: 16px;
  }
  /* Устройство: переключатель словами, как «Себе / В подарок» на покупке. */
  .seg {
    display: flex;
    gap: 2px;
    margin-top: 20px;
    padding: 3px;
    border-radius: var(--au-r-ctl);
    background: var(--au-veil-1);
    box-shadow: inset 0 0 0 1px var(--au-hair);
  }
  .plat {
    appearance: none;
    position: relative;
    flex: 1 1 auto;
    height: 36px;
    padding: 0 10px;
    border: 0;
    border-radius: 11px;
    background: transparent;
    color: var(--hint-on-tone);
    font: 500 14px/1 var(--font);
    white-space: nowrap;
    cursor: pointer;
    touch-action: manipulation;
  }
  .plat::after {
    content: '';
    position: absolute;
    inset: -4px 0;
  }
  .plat.on {
    background: var(--surface);
    box-shadow: 0 1px 2px color-mix(in srgb, black 12%, transparent), 0 0 0 1px var(--au-hair);
    color: var(--text);
  }
  /* Шаги: номер простой цифрой слева, без кружков и линий. */
  .steps {
    margin: 24px 0 0;
    padding: 0 16px;
    list-style: none;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
  }
  .step {
    display: flex;
    align-items: baseline;
    gap: 14px;
    padding: 16px 0;
  }
  .step + .step {
    border-top: 1px solid var(--au-hair);
  }
  .n {
    width: 14px;
    flex: none;
    color: var(--hint);
    font-size: 17px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .body {
    flex: 1;
    min-width: 0;
  }
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin: -6px 0;
  }
  h3 {
    font-size: 17px;
    font-weight: 600;
    letter-spacing: -0.015em;
  }
  .body p {
    margin-top: 4px;
    color: var(--hint);
    font-size: 14px;
    line-height: 1.4;
    text-wrap: pretty;
  }
  .row p {
    margin: 0;
    text-align: right;
  }
  .body .btn.wide {
    margin-top: 14px;
  }
  .copy :global(.au-i) {
    color: var(--ok);
  }
  .other .val {
    max-width: 45%;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .sheet-t {
    margin: 20px 0 16px;
    font-size: 22px;
    font-weight: 600;
    letter-spacing: -0.025em;
  }
  .apps {
    text-align: left;
  }
</style>
