<script lang="ts">
  // Плашка предупреждения под картой: суть, пояснение и своя кнопка, цвет по поводу. Что предупреждать, решает
  // модель (homeNotice): кончилась, мягкий доступ, скоро кончится, ни одного устройства. Повода нет: плашки нет.
  // Кнопка справа от текста; на телефоне (плашка уже 420 px) она уходит под текст, к его левому краю.
  import { useT } from '../../../lib/context'
  import { haptic } from '../../../lib/telegram'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { homeNotice } from '../../model/notice'
  import Icon from './Icon.svelte'

  interface Props {
    me: MeResponse
    /** Сколько устройств у абонента; null, пока не знаем или раздел выключен. */
    devices: number | null
  }
  let { me, devices }: Props = $props()
  const t = useT()
  const { router, tg } = useApp()

  const n = $derived(homeNotice(me, devices))

  function go(to: string) {
    haptic(tg, 'light')
    router.go(to)
  }
</script>

{#if n}
  <div class="wrap rise d2">
    <div class="notice {n.tone}" role="status">
      <span class="ic"><Icon name={n.kind === 'no_devices' ? 'plug' : 'alert'} size={20} /></span>
      <p><b>{$t(n.title.key, n.title.vars)}</b>{$t(n.text.key, n.text.vars)}</p>
      <button class="go" type="button" onclick={() => go(n.action.to)}>{$t(n.action.key)}</button>
    </div>
  </div>
{/if}

<style>
  .wrap {
    container-type: inline-size;
    margin-top: 20px;
  }
  .notice {
    --tone: var(--warn);
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px 12px;
    padding: 12px 12px 12px 14px;
    border-radius: 16px;
    background: color-mix(in srgb, var(--tone) 11%, var(--surface));
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--tone) 18%, transparent);
  }
  .danger {
    --tone: var(--danger);
  }
  .accent {
    --tone: var(--accent);
  }
  .ic {
    align-self: flex-start;
    display: grid;
    place-items: center;
    width: 20px;
    height: 22px;
    color: var(--tone);
  }
  p {
    flex: 1 1 170px;
    margin: 0;
    color: var(--text);
    font: 400 14px/20px var(--font);
    text-wrap: pretty;
  }
  b {
    display: block;
    /* Цвет повода с долей текста: на подложке того же цвета заголовок держит контраст на любой палитре. */
    color: color-mix(in oklab, var(--tone) 80%, var(--text));
    font: 600 15px/21px var(--font);
    letter-spacing: -0.01em;
  }
  .accent b {
    color: var(--text);
  }
  .go {
    flex: none;
    min-height: 40px;
    padding: 0 18px;
    border: 0;
    border-radius: 999px;
    background: var(--surface);
    box-shadow: 0 1px 2px rgb(0 0 0 / 0.06), inset 0 0 0 1px var(--hair);
    color: var(--text);
    font: 600 14px/1 var(--font);
    cursor: pointer;
  }
  @container (max-width: 419px) {
    p {
      flex-basis: calc(100% - 32px);
    }
    .go {
      margin-left: 32px;
      min-height: 36px;
    }
  }
  .accent .go {
    background: var(--accent);
    box-shadow: none;
    color: var(--accent-text);
  }
  .go:active {
    transform: scale(0.97);
  }
  @media (prefers-reduced-motion: reduce) {
    .go:active {
      transform: none;
    }
  }
</style>
