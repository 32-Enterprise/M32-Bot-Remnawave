<script lang="ts">
  // Значок вида «Свет» из icons.ts. Всегда украшение: смысл несёт подпись рядом.
  // stroke задаёт толщину линейных частей (галочка, шеврон, плюс); залитые формы от неё не меняются.
  import { AURA_ICONS, type AuraIcon } from './icons'

  interface Props {
    name: AuraIcon
    size?: number
    stroke?: number
  }
  let { name, size = 24, stroke = 1.75 }: Props = $props()
</script>

<svg class="au-i" viewBox="0 0 24 24" width={size} height={size} stroke-width={stroke * 1.43} aria-hidden="true">{@html AURA_ICONS[name]}</svg>

<style>
  .au-i {
    flex: none;
    display: block;
    fill: currentColor;
    fill-rule: evenodd;
    stroke: currentColor;
  }
  .au-i :global(*) {
    stroke: none;
  }
  .au-i :global(.s) {
    fill: none;
    stroke: inherit;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .au-i :global(.b) {
    opacity: var(--i-b, 0.38);
  }
</style>
