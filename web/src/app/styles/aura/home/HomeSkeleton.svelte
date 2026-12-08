<script lang="ts">
  // Скелет главной в её форме: строка бренда, циферблат с бегущим светом, метка, четыре круга, плитки.
  import { useT } from '../../../../lib/context'
  import Dial from '../ui/Dial.svelte'
  import Light from '../ui/Light.svelte'

  const t = useT()
</script>

<main class="home au-home" aria-busy="true">
  <span class="au-sr" role="status">{$t('app.loading')}</span>
  <section class="scene" aria-hidden="true">
    <Light dim />
    <div class="bar"><span class="au-sk brand"></span><span class="au-sk pill"></span></div>
    <Dial frac={0} loading>
      <span class="au-sk cap"></span>
      <span class="au-sk big"></span>
      <span class="au-sk until"></span>
    </Dial>
    <div class="status"><span class="au-sk chip"></span></div>
    <div class="acts">
      {#each [1, 2, 3, 4] as n (n)}
        <span class="act"><span class="au-sk orb"></span><span class="au-sk word"></span></span>
      {/each}
    </div>
  </section>
  <section class="bento" aria-hidden="true">
    <span class="au-tile tall">
      <span class="au-sk num"></span>
      <span class="slots">{#each [1, 2, 3, 4, 5] as n (n)}<span class="au-sk"></span>{/each}</span>
    </span>
    <span class="au-tile">
      <span class="au-sk glyph"></span>
      <span class="au-sk v104"></span>
    </span>
    <span class="au-tile">
      <span class="au-sk l60"></span>
      <span class="au-sk v72"></span>
      <span class="au-sk m88"></span>
    </span>
  </section>
</main>

<style>
  .home {
    position: relative;
    isolation: isolate;
    max-width: 480px;
    margin: 0 auto;
    padding: var(--au-top) 16px calc(var(--safe-bottom) + 112px);
  }
  .scene {
    position: relative;
    isolation: isolate;
  }
  .bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 52px;
  }
  .brand {
    width: 132px;
    height: 30px;
    border-radius: 9px;
  }
  .pill {
    width: 84px;
    height: 36px;
    border-radius: 18px;
  }
  .status {
    display: flex;
    justify-content: center;
    margin-top: 16px;
  }
  .acts {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 4px;
    margin-top: 22px;
  }
  .act {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
  }
  .orb {
    width: 54px;
    height: 54px;
    border-radius: 50%;
  }
  .bento {
    display: grid;
    grid-template-columns: 1.12fr 1fr;
    gap: 8px;
    margin-top: 28px;
  }
  .au-tile {
    padding: 16px;
  }
  .tall {
    grid-row: span 2;
    display: flex;
    flex-direction: column;
  }
  .slots {
    display: grid;
    gap: 4px;
    margin-top: auto;
    padding-top: 14px;
  }
  .cap {
    width: 64px;
    height: 12px;
  }
  .big {
    width: 104px;
    height: 56px;
    margin-top: 12px;
    border-radius: 14px;
  }
  .until {
    width: 96px;
    height: 14px;
    margin-top: 12px;
  }
  .chip {
    width: 168px;
    height: 32px;
    border-radius: 16px;
  }
  .word {
    width: 52px;
    height: 10px;
    margin-top: 4px;
  }
  .num {
    width: 96px;
    height: 34px;
    border-radius: 10px;
  }
  .glyph {
    width: 52px;
    height: 26px;
    border-radius: 13px;
  }
  .l60 {
    width: 60px;
    height: 12px;
  }
  .v104 {
    width: 104px;
    height: 16px;
    margin-top: 10px;
  }
  .v72 {
    width: 72px;
    height: 22px;
    margin-top: 12px;
  }
  .m88 {
    width: 88px;
    height: 12px;
    margin-top: 10px;
  }
  .slots .au-sk {
    height: 24px;
    border-radius: 7px;
  }
</style>
