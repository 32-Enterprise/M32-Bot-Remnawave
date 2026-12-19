<script lang="ts">
  import type { PaletteView } from '../lib/types.gen'
  import BrandColor from './BrandColor.svelte'
  import PaletteSample from './PaletteSample.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'

  // Экран «Цвет бренда»: выбор цвета (BrandColor) и живой пример кабинета в двух сторонах по черновику.
  let preview = $state<PaletteView | null>(null)
</script>

<ScreenHead title="Цвет бренда" note="Цвета кабинета, Mini App и админки: готовый набор или свой цвет." />

<div class="split palette">
  <section class="box">
    <h2 class="first">Набор</h2>
    <BrandColor bind:preview />
  </section>

  {#if preview}
    <div class="samples" aria-label="Пример кабинета">
      <PaletteSample side={preview.light} title="Светлая" />
      <PaletteSample side={preview.dark} title="Тёмная" />
    </div>
  {/if}
</div>

<style>
  h2.first {
    margin-top: 0;
  }
  .samples {
    display: grid;
    gap: 12px;
  }
</style>
