<script lang="ts">
  import Import from './Import.svelte'
  import Migrate from './Migrate.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
</script>

<ScreenHead
  title="Перенос"
  note="Абоненты из панели или из другого бота. Пробный прогон только читает и показывает отчёт, запись после «Да» в боте."
/>
<!-- Два источника рядом карточками, правило про пробный прогон одно, в шапке. -->
<div class="two">
  <Import />
  <Migrate />
</div>

<style>
  .two {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px;
    align-items: start;
  }
  .two > :global(.box) {
    margin: 0;
  }
  @media (max-width: 1100px) {
    .two {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
