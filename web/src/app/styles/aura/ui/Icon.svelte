<script lang="ts">
  // Значок вида «Свет» из icons.ts. Всегда украшение: смысл несёт подпись рядом.
  import { AURA_ICONS, type AuraIcon } from './icons'

  interface Props {
    name: AuraIcon
    size?: number
    stroke?: number
  }
  let { name, size = 24, stroke = 1.75 }: Props = $props()
</script>

<svg class="au-i" viewBox="0 0 24 24" width={size} height={size} aria-hidden="true">
  <path d={AURA_ICONS[name]} fill="none" stroke="currentColor" stroke-width={stroke} stroke-linecap="round" stroke-linejoin="round" />
</svg>

<style>
  .au-i {
    flex: none;
    display: block;
  }
</style>
