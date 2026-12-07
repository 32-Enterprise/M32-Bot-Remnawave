<script lang="ts">
  import { ICONS, type IconName } from './icons'

  // Линейный значок 16x16 цветом текста рядом. Разметка значков постоянная, из icons.ts, ввода в ней нет.
  let { name, size = 16, cls = '' }: { name: IconName; size?: number; cls?: string } = $props()
</script>

<svg class="i {cls}" width={size} height={size} viewBox="0 0 16 16" aria-hidden="true">{@html ICONS[name]}</svg>
