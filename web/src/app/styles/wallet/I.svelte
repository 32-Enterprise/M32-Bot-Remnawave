<script lang="ts">
  // Значок вида «Кошелёк» из icons.ts. Украшение: смысл несёт подпись рядом.
  // Размер и цвет задаёт parts.css по классу; заливку и толщину линейных частей задаёт этот файл.
  import { W_ICONS, type WIcon } from './icons'

  interface Props {
    name: WIcon
    /** Размер из parts.css: s16, s18, s20 или пусто для 24. */
    size?: '' | 's16' | 's18' | 's20'
    /** Тихая стрелка в конце строки. */
    chev?: boolean
  }
  let { name, size = '', chev = false }: Props = $props()
</script>

<svg class={chev ? 'w-chev' : `w-i ${size}`} viewBox="0 0 24 24" aria-hidden="true">{@html W_ICONS[name]}</svg>

<style>
  .w-i {
    fill: currentColor;
    fill-rule: evenodd;
  }
  svg :global(*) {
    stroke: none;
  }
  svg :global(.s) {
    fill: none;
    stroke: inherit;
    stroke-width: 2.6;
  }
  .s16 :global(.s),
  .w-chev :global(.s) {
    stroke-width: 3;
  }
  .s18 :global(.s),
  .s20 :global(.s) {
    stroke-width: 2.75;
  }
  svg :global(.b) {
    opacity: var(--i-b, 0.38);
  }
</style>
