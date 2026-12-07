<script lang="ts">
  // Значок из набора icons.ts. Всегда украшение: смысл несёт подпись рядом.
  import { ICONS, type IconName } from './icons'

  interface Props {
    name: IconName
    size?: number
    stroke?: number
  }
  let { name, size = 22, stroke = 1.8 }: Props = $props()
</script>

<svg viewBox="0 0 24 24" width={size} height={size} aria-hidden="true">
  <path d={ICONS[name]} fill="none" stroke="currentColor" stroke-width={stroke} stroke-linecap="round" stroke-linejoin="round" />
</svg>

<style>
  svg {
    flex: none;
    display: block;
  }
</style>
