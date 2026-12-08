<script lang="ts">
  // Сумма крупно: число жирным, знак валюты из текста app.money мельче и тише.
  import { useT } from '../../../lib/context'
  import { moneyParts } from './format'

  interface Props {
    kop: number
    lang: string
  }
  let { kop, lang }: Props = $props()
  const t = useT()
  const m = $derived(moneyParts($t, kop, lang))
</script>

{#if m.before}<small>{m.before}</small>{/if}{m.num}{#if m.after}<small>{m.after}</small>{/if}
