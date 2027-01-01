<script lang="ts">
  import { ICONS, type IconName } from './icons'

  // Значок цветом текста рядом, по умолчанию 16x16. Разметка значков постоянная, из icons.ts, ввода в ней нет.
  // Пункт меню, где стоит пользователь (aria-current), получает значок залитым целиком.
  let { name, size = 16, cls = '' }: { name: IconName; size?: number; cls?: string } = $props()
</script>

<svg class="i {cls}" width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">{@html ICONS[name]}</svg>

<style>
  .i {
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
    stroke-width: 2.6;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .i :global(.b) {
    opacity: 0.4;
  }
  :global([aria-current='page']) > .i :global(.b) {
    opacity: 0.55;
  }
</style>
