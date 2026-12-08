<script lang="ts">
  // Значок вида «Карта». Всегда украшение: смысл несёт подпись рядом.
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
    fill: none;
    stroke: currentColor;
    stroke-width: var(--i-w, 1.75);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
</style>
