<script lang="ts">
  // Строка внимания под действиями: подписка скоро кончится, идёт мягкий доступ или кончилась. Цвет состояния
  // и подпись словами, рядом «Продлить». Нет повода, нет строки.
  import { useT } from '../../../lib/context'
  import type { SubView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import type { HomeKind } from '../../model/home'
  import Icon from './Icon.svelte'

  interface Props {
    sub: SubView
    kind: HomeKind
    /** Сколько устройств остановится; null, пока не знаем или раздел выключен. */
    devices: number | null
  }
  let { sub, kind, devices }: Props = $props()
  const t = useT()
  const { router } = useApp()

  const ended = $derived(kind === 'expired')
  const title = $derived(ended ? $t('app.card_ended') : sub.state === 'grace' ? $t('app.home_status_grace') : $t('app.card_ending'))
  const hint = $derived(ended ? $t('app.card_ended_hint') : devices ? $t('app.card_ending_devices', { n: devices }) : $t('app.card_ending_hint'))
</script>

<div class="attn rise d4" class:ended role="status">
  <span class="ico"><Icon name={ended ? 'alert' : 'clock'} size={22} /></span>
  <span class="txt"><span class="t">{title}</span><span class="s">{hint}</span></span>
  <button class="btn sm" type="button" onclick={() => router.go('/buy')}>{$t(sub.trial ? 'app.home_buy' : 'app.home_renew')}</button>
</div>

<style>
  .attn {
    display: grid;
    grid-template-columns: 40px minmax(0, 1fr) auto;
    align-items: center;
    gap: 12px;
    margin-top: 28px;
    padding: 12px 12px 12px 16px;
    border-radius: 20px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
  }
  .ico {
    display: grid;
    place-items: center;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background: color-mix(in srgb, var(--warn) 16%, transparent);
    color: var(--warn);
  }
  .ended .ico {
    background: color-mix(in srgb, var(--danger) 14%, transparent);
    color: var(--danger);
  }
  .t {
    display: block;
    font: 500 16px/20px var(--font);
    letter-spacing: -0.01em;
  }
  .s {
    display: block;
    margin-top: 2px;
    color: var(--hint);
    font: 400 13px/18px var(--font);
  }
  .sm {
    position: relative;
    min-height: 40px;
    padding: 0 16px;
    border-radius: 20px;
    font-size: 15px;
  }
  .sm::after {
    content: '';
    position: absolute;
    inset: -4px;
  }
</style>
