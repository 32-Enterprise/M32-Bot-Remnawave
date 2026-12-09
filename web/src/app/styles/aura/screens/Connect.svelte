<script lang="ts">
  // Подключение тремя шагами на одной карточке: поставить приложение, добавить подписку одной кнопкой, включить VPN
  // в приложении. Устройство выбирается плиткой, ниже запасные пути: ссылка и QR-код (шторкой), другое приложение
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
  import Handoff from '../connect/Handoff.svelte'
  import QrSheet from '../connect/QrSheet.svelte'
  import Icon from '../ui/Icon.svelte'
  import type { AuraIcon } from '../ui/icons'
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
  const ICON: Record<Platform, AuraIcon> = { ios: 'phone', android: 'android', desktop: 'laptop' }
  const m = $derived($me.status === 'ready' ? $me.data : null)

  function add(url: string) {
    haptic(tg, 'light')
    openExternal(tg, win, url)
  }
</script>

<Page title={$t('app.connect_title')}>
  {#snippet hint()}{$t('app.aura_connect_hint')}{/snippet}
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
          <h2 class="au-sec small">{$t('app.aura_device')}</h2>
          <div class="plats au-rise au-d1" role="radiogroup" aria-label={$t('app.aura_device')}>
            {#each PLATFORMS as p (p)}
              <button class="plat au-press" class:on={platform === p} type="button" role="radio" aria-checked={platform === p} onclick={() => (platform = p)}>
                <Icon name={ICON[p]} size={22} />{$t('app.platform_' + p)}
              </button>
            {/each}
          </div>
          {#if a}
            <ol class="steps au-rise au-d2">
              <li class="step">
                <span class="node">1</span>
                <div class="body">
                  <h3>{$t('app.aura_get_app', { app: a.name })}</h3>
                  <p>{$t('app.aura_get_app_hint')}</p>
                  {#if a.stores[platform]}
                    <button class="btn soft au-sm" type="button" onclick={() => openExternal(tg, win, a.stores[platform] ?? '')}>{$t('app.connect_store')}</button>
                  {:else}
                    <p>{$t('app.connect_no_store')}</p>
                  {/if}
                </div>
              </li>
              <li class="step now">
                <span class="node">2</span>
                <div class="body">
                  <h3>{$t('app.aura_step_add')}</h3>
                  <p>{$t('app.aura_add_hint', { app: a.name, name: m?.app_name ?? '' })}</p>
                  <Handoff app={a.name} name={m?.app_name ?? ''} />
                  <button class="btn wide" type="button" onclick={() => add(a.open_url)}>{$t('app.connect_add', { app: a.name })}</button>
                </div>
              </li>
              <li class="step">
                <span class="node">3</span>
                <div class="body">
                  <h3>{$t('app.aura_turn_on', { app: a.name })}</h3>
                  <p>{$t('app.aura_turn_on_hint', { app: a.name })}</p>
                </div>
              </li>
            </ol>
          {/if}
          <h2 class="au-sec small">{$t('app.aura_if_failed')}</h2>
          <div class="pair au-rise au-d3">
            <button class="au-tile au-press" type="button" onclick={() => clip.copy(c.sub_url)}>
              <span class="au-ico acc"><Icon name={clip.copied ? 'check' : 'copy'} size={20} /></span>
              <span class="val">{clip.copied ? $t('app.connect_copied') : $t('app.aura_link')}</span>
              <span class="mini">{$t('app.aura_link_hint')}</span>
            </button>
            <button class="au-tile au-press" type="button" onclick={() => (open = 'qr')}>
              <span class="au-ico acc"><Icon name="qr" size={20} /></span>
              <span class="val">{$t('app.aura_qr')}</span>
              <span class="mini">{$t('app.aura_qr_hint')}</span>
            </button>
          </div>
          {#if c.apps.length > 1}
            <button class="au-group au-row compact au-press other" type="button" onclick={() => (open = 'apps')}>
              <span class="au-ico sm"><Icon name="grid" size={20} /></span>
              <span class="txt"><span class="t">{$t('app.aura_other_app')}</span><span class="s">{c.apps.filter((x) => x.id !== a?.id).map((x) => x.name).join(', ')}</span></span>
              <span class="au-chev"><Icon name="chev" size={18} stroke={2} /></span>
            </button>
          {/if}
          {#if c.other}
            {@const other = c.other}
            <button class="au-group au-row compact au-press other" type="button" onclick={() => openChat(tg, win, other.url)}>
              <span class="au-ico sm"><Icon name="link" size={20} /></span>
              <span class="txt"><span class="t">{other.text}</span></span>
              <span class="au-chev"><Icon name="ext" size={18} stroke={2} /></span>
            </button>
          {/if}
          {#if open === 'qr'}
            <QrSheet url={c.sub_url} onclose={() => (open = '')} />
          {:else if open === 'apps'}
            <Sheet label={$t('app.aura_other_app')} onclose={() => (open = '')}>
              <h2 class="sheet-t">{$t('app.aura_other_app')}</h2>
              <div class="au-group compact apps" role="radiogroup" aria-label={$t('app.aura_other_app')}>
                {#each c.apps as x (x.id)}
                  <button class="au-row" type="button" role="radio" aria-checked={x.id === a?.id} onclick={() => ((chosen = x.id), (open = ''))}>
                    <span class="au-ico sm tile">{x.name.slice(0, 1)}</span>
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
  .plats {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 6px;
  }
  .plat {
    appearance: none;
    height: 72px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 5px;
    border: 0;
    border-radius: var(--au-r-ctl);
    background: var(--surface);
    box-shadow: var(--au-raise);
    color: var(--hint);
    font: 500 12px/1.2 var(--font);
  }
  .plat :global(.au-i) {
    color: var(--text);
    opacity: 0.7;
  }
  .plat.on {
    background: radial-gradient(100% 100% at 50% 0%, color-mix(in srgb, var(--accent) 16%, transparent), transparent 70%), var(--surface);
    box-shadow: inset 0 0 0 2px var(--accent);
    color: var(--text);
  }
  .plat.on :global(.au-i) {
    color: var(--link);
    opacity: 1;
  }
  .steps {
    margin: 24px 0 0;
    padding: 20px 16px 8px;
    list-style: none;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
  }
  .step {
    position: relative;
    display: flex;
    gap: 14px;
    padding-bottom: 20px;
  }
  .step:not(:last-child)::before {
    content: '';
    position: absolute;
    left: 13px;
    top: 32px;
    bottom: 4px;
    width: 2px;
    border-radius: 1px;
    background: var(--au-hair);
  }
  .node {
    width: 28px;
    height: 28px;
    flex: none;
    display: grid;
    place-items: center;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.5px var(--line);
    color: var(--hint);
    font-size: 14px;
    font-weight: 600;
  }
  .now .node {
    background: var(--au-fill);
    box-shadow: 0 0 0 4px color-mix(in srgb, var(--accent) 20%, transparent);
    color: var(--au-on-fill);
  }
  .body {
    flex: 1;
    min-width: 0;
    padding-top: 3px;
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
  .body .btn {
    margin-top: 12px;
  }
  .pair {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .pair .val {
    margin-top: 12px;
  }
  .other {
    margin-top: 8px;
  }
  /* Каждая запасная строка своей карточкой: разделителя строк сверху не нужно. */
  .au-group.other + .au-group.other::before {
    content: none;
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
  .tile {
    font-weight: 650;
  }
</style>
