<script lang="ts">
  // Три шага подключения группой: знак сервиса тянется к приложению бегущими точками, под ним что произойдёт,
  // дальше установить (кнопка в магазин), добавить подписку (кнопка внизу экрана) и включить VPN в приложении.
  import { useT } from '../../../lib/context'
  import { openExternal } from '../../../lib/telegram'
  import type { AppView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import type { Platform } from '../../platform'
  import Logo from '../../ui/Logo.svelte'
  import { marked } from './format'

  interface Props {
    app: AppView
    platform: Platform
    /** Название сервиса. */
    brand: string
  }
  let { app, platform, brand }: Props = $props()
  const t = useT()
  const { tg, win } = useApp()
  const store = $derived(app.stores[platform] ?? '')
  const caption = $derived(marked($t, 'app.wallet_connect_caption', { name: brand, app: app.name }, 'name'))
</script>

<section class="w-group w-gap w-rise d2">
  <div class="shake" aria-hidden="true">
    <span class="mark"><Logo size={52} /></span>
    <span class="dots"><i></i><i></i><i></i><i></i></span>
    <span class="w-app">{app.name.slice(0, 1)}</span>
  </div>
  <p class="caption">{caption.before}<b>{caption.mid}</b>{caption.after}</p>
  <ol class="steps">
    <li class="step">
      <span class="n">1</span>
      <span class="w-t"><b>{$t('app.wallet_step_install', { app: app.name })}</b><small>{store ? $t('app.wallet_step_install_hint') : $t('app.connect_no_store')}</small></span>
      {#if store}<button class="w-btn small soft w-tap" type="button" onclick={() => openExternal(tg, win, store)}>{$t('app.connect_store')}</button>{/if}
    </li>
    <li class="step now">
      <span class="n">2</span>
      <span class="w-t"><b>{$t('app.wallet_step_add')}</b><small class="wrap">{$t('app.wallet_step_add_hint', { app: app.name })}</small></span>
    </li>
    <li class="step">
      <span class="n">3</span>
      <span class="w-t"><b>{$t('app.wallet_step_on', { app: app.name })}</b><small class="wrap">{$t('app.wallet_step_on_hint')}</small></span>
    </li>
  </ol>
</section>

<style>
  .shake {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 12px;
    padding: 22px 16px 6px;
  }
  .mark {
    width: 52px;
    height: 52px;
    overflow: hidden;
    border-radius: 15px;
    background: var(--w-primary);
  }
  .dots {
    display: flex;
    gap: 6px;
  }
  .dots i {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: var(--link);
    opacity: 0.25;
    animation: hop 1.2s ease-in-out infinite;
  }
  .dots i:nth-child(2) {
    animation-delay: 0.15s;
  }
  .dots i:nth-child(3) {
    animation-delay: 0.3s;
  }
  .dots i:nth-child(4) {
    animation-delay: 0.45s;
  }
  @keyframes hop {
    40% {
      opacity: 1;
    }
  }
  .caption {
    padding: 8px 24px 4px;
    text-align: center;
    font-size: 15px;
    line-height: 20px;
    color: var(--hint);
    text-wrap: balance;
  }
  .caption b {
    color: var(--text);
    font-weight: 600;
  }
  .steps {
    margin: 0;
    padding: 8px 0 4px;
    list-style: none;
  }
  .step {
    position: relative;
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 72px;
    padding: 10px 16px;
  }
  .n {
    position: relative;
    z-index: 1;
    width: 30px;
    height: 30px;
    flex: none;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: var(--w-fill);
    font-size: 15px;
    font-weight: 700;
  }
  .now .n {
    background: var(--w-primary);
    color: var(--w-on-primary);
    box-shadow: 0 0 0 4px color-mix(in srgb, var(--accent) 18%, transparent);
  }
  /* Нить между шагами. */
  .step + .step::after {
    content: '';
    position: absolute;
    left: 30.25px;
    top: -26px;
    height: 42px;
    border-left: 1.5px solid var(--line);
  }
  .wrap {
    text-wrap: pretty;
  }
</style>
