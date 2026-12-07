<script lang="ts">
  // Значок тарифа: точек столько, сколько устройств (без лимита и от 10 две строки по пять). Тарифы различаются
  // формой, а не только названием.
  import { planDots } from '../view'

  interface Props {
    devices: number
  }
  let { devices }: Props = $props()
</script>

<svg class="plan" viewBox="0 0 24 24" width="22" height="22" aria-hidden="true">
  {#each planDots(devices) as [cx, cy, r], i (i)}<circle {cx} {cy} {r} />{/each}
</svg>

<style>
  .plan {
    display: block;
    fill: currentColor;
  }
</style>
