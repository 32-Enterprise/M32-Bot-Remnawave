<script lang="ts">
  // Значок вида «Кошелёк» из icons.ts. Украшение: смысл несёт подпись рядом.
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
