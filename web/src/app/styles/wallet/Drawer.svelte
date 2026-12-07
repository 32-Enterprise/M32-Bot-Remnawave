<script lang="ts">
  // Шторка снизу поверх экрана и панели вкладок: затемнение, ручка, крестик. Закрывается крестиком, нажатием
  // на затемнение и клавишей Escape, фокус переходит в шторку. Слой переносится в body: у экрана свой слой
  // наложения (сдвиг при смене экрана), без переноса панель вкладок легла бы поверх шторки.
  import type { Snippet } from 'svelte'
  import { useT } from '../../../lib/context'
  import I from './I.svelte'

  interface Props {
    /** id заголовка внутри шторки. */
    labelledby: string
    onclose: () => void
    children: Snippet
  }
  let { labelledby, onclose, children }: Props = $props()
  const t = useT()
  let box = $state<HTMLElement>()
  $effect(() => box?.focus())

  function toBody(node: HTMLElement) {
    document.body.append(node)
    return () => node.remove()
  }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onclose()} />

<div class="spot">
  <div class="layer" {@attach toBody}>
    <div class="scrim" aria-hidden="true" onclick={onclose}></div>
    <div class="drawer w-screen" role="dialog" aria-modal="true" aria-labelledby={labelledby} tabindex="-1" bind:this={box}>
      <div class="grab" aria-hidden="true"></div>
      <div class="top">
        <button class="close w-tap" type="button" aria-label={$t('app.wallet_close')} onclick={onclose}><I name="x" size="s16" /></button>
      </div>
      {@render children()}
    </div>
  </div>
</div>

<style>
  .spot {
    display: none;
  }
  .drawer:focus {
    outline: none;
  }
  .scrim {
    position: fixed;
    inset: 0;
    z-index: 55;
    background: var(--w-scrim);
    animation: fade 240ms ease both;
  }
  @keyframes fade {
    from {
      opacity: 0;
    }
  }
  .drawer {
    position: fixed;
    inset: auto 0 0 0;
    z-index: 56;
    min-height: 0;
    max-height: calc(100dvh - var(--safe-top) - 24px);
    overflow-y: auto;
    padding: 8px max(16px, var(--safe-right)) calc(var(--safe-bottom) + 16px) max(16px, var(--safe-left));
    border-radius: 28px 28px 0 0;
    background: var(--w-card);
    box-shadow: 0 -12px 40px -12px rgb(0 0 0 / 0.4);
    text-align: center;
    animation: up 380ms cubic-bezier(0.2, 0.9, 0.3, 1) both;
  }
  @keyframes up {
    from {
      transform: translateY(100%);
    }
  }
  .grab {
    width: 36px;
    height: 5px;
    margin: 0 auto 8px;
    border-radius: 3px;
    background: var(--w-fill-2);
  }
  .top {
    display: flex;
    justify-content: flex-end;
    height: 30px;
    margin-bottom: -10px;
  }
  .close {
    position: relative;
    width: 30px;
    height: 30px;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: var(--w-fill);
    color: var(--hint);
  }
  .close::after {
    content: '';
    position: absolute;
    inset: -7px;
  }
  .close :global(.w-i) {
    stroke-width: 2.6;
  }
</style>
