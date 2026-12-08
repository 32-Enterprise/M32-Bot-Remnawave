<script lang="ts">
  // Значок вида «Карта». Всегда украшение: смысл несёт подпись рядом.
  // Толщину линейных частей (галочка, шеврон) задаёт --i-w места, где стоит значок; заливке она не нужна.
  import { ICONS, type CardIcon } from './icons'

  interface Props {
    name: CardIcon
    size?: number
  }
  let { name, size = 24 }: Props = $props()
</script>

<svg class="i" viewBox="0 0 24 24" width={size} height={size} aria-hidden="true">{@html ICONS[name]}</svg>

<style>
  .i {
    flex: none;
    display: block;
    fill: currentColor;
    fill-rule: evenodd;
    stroke: currentColor;
  }
  .i :global(*) {
    stroke: none;
  }
  .i :global(.s) {
    fill: none;
    stroke: inherit;
    stroke-width: calc(var(--i-w, 1.75) * 1.43);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .i :global(.b) {
    opacity: var(--i-b, 0.38);
  }
</style>
