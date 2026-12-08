<script lang="ts">
  // Значок из набора icons.ts. Всегда украшение: смысл несёт подпись рядом.
  // stroke задаёт толщину линейных частей (шеврон «Назад»). Внутри выбранного места (aria-current, вкладка
  // внизу) вторичная часть залита целиком, у остальных вкладок тот же силуэт легче.
  import { ICONS, type IconName } from './icons'

  interface Props {
    name: IconName
    size?: number
    stroke?: number
  }
  let { name, size = 22, stroke = 1.8 }: Props = $props()
</script>

<svg class="ic" viewBox="0 0 24 24" width={size} height={size} stroke-width={stroke * 1.43} aria-hidden="true">{@html ICONS[name]}</svg>

<style>
  .ic {
    flex: none;
    display: block;
    fill: currentColor;
    fill-rule: evenodd;
    stroke: currentColor;
  }
  .ic :global(*) {
    stroke: none;
  }
  .ic :global(.s) {
    fill: none;
    stroke: inherit;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .ic :global(.b) {
    opacity: var(--i-b, 0.38);
    transition: opacity 0.18s ease;
  }
  :global([aria-current='page']) > .ic {
    --i-b: 1;
  }
</style>
