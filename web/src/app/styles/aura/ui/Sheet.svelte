<script lang="ts">
  // Шторка снизу поверх экрана: затемнение, ручка, крестик, содержимое по центру. Закрывается крестиком,
  // нажатием на затемнение и клавишей Esc; фокус переходит в шторку. Слой переносится в body: у экрана свой
  // слой наложения, и без переноса панель вкладок оказалась бы поверх шторки.
  import type { Snippet } from 'svelte'
  import { useT } from '../../../../lib/context'
  import Icon from './Icon.svelte'

  interface Props {
    label: string
    onclose: () => void
    children: Snippet
  }
  let { label, onclose, children }: Props = $props()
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
    <button class="scrim" type="button" tabindex="-1" aria-label={$t('app.aura_close')} onclick={onclose}></button>
    <div class="sheet" role="dialog" aria-modal="true" aria-label={label} tabindex="-1" bind:this={box}>
      <i class="grip" aria-hidden="true"></i>
      <button class="au-icon-btn x" type="button" aria-label={$t('app.aura_close')} onclick={onclose}><Icon name="x" size={18} stroke={2} /></button>
      {@render children()}
    </div>
  </div>
</div>

<style>
  .spot {
    display: none;
  }
  .scrim {
    position: fixed;
    inset: 0;
    z-index: 45;
    border: 0;
    background: color-mix(in srgb, black 42%, transparent);
    animation: fade 260ms var(--au-ease) backwards;
  }
  .sheet {
    position: fixed;
    z-index: 48;
    left: 0;
    right: 0;
    bottom: 0;
    max-width: 480px;
    margin: 0 auto;
    padding: 12px 20px calc(var(--au-bottom) + 12px);
    border-radius: 28px 28px 0 0;
    background: var(--surface);
    box-shadow: 0 -20px 60px -20px color-mix(in srgb, black 50%, transparent), 0 0 0 1px var(--au-hair);
    text-align: center;
    outline: none;
    animation: up 420ms var(--au-ease) backwards;
  }
  .grip {
    display: block;
    width: 36px;
    height: 5px;
    margin: 0 auto;
    border-radius: 3px;
    background: color-mix(in srgb, var(--hint) 40%, transparent);
  }
  .x {
    position: absolute;
    top: 14px;
    right: 14px;
    width: 32px;
    height: 32px;
    border-radius: 16px;
    color: var(--hint);
  }
  /* Крестик 32 px на вид, касание 44 px. */
  .x::after {
    inset: -6px;
  }
  @keyframes fade {
    from {
      opacity: 0;
    }
  }
  @keyframes up {
    from {
      transform: translateY(100%);
    }
  }
</style>
