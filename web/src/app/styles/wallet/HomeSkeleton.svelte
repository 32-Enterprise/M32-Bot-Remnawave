<script lang="ts">
  // Скелет главной «Кошелька»: сцена с медальоном и четырьмя кругами, лист со строкой, двумя плитками и группой.
  // Текст «Загрузка» есть для чтеца экрана.
  import { useT } from '../../../lib/context'
  import Seal from './Seal.svelte'

  const t = useT()
</script>

<div class="w-screen" role="status" aria-live="polite">
  <span class="w-sr">{$t('app.loading')}</span>
  <header class="hero" aria-hidden="true">
    <div class="bar"><i class="w-sk mark"></i><i class="w-sk round"></i></div>
    <i class="w-sk label"></i>
    <span class="stage"><Seal /><i class="w-sk figure"></i></span>
    <i class="w-sk chip"></i>
    <div class="acts">
      {#each { length: 4 }, i (i)}<span class="act"><span class="disc"></span><i class="w-sk cap"></i></span>{/each}
    </div>
  </header>
  <main class="sheet" aria-hidden="true">
    <div class="w-group w-row big"><i class="w-sk sq"></i><span class="w-t"><i class="w-sk l1"></i><i class="w-sk l2"></i></span></div>
    <div class="w-tiles">
      {#each { length: 2 }, i (i)}<div class="w-tile"><i class="w-sk k"></i><i class="w-sk v"></i><i class="w-sk n"></i></div>{/each}
    </div>
    <div class="w-group w-gap">
      {#each { length: 3 }, i (i)}<div class="w-row"><i class="w-sk sm"></i><span class="w-t"><i class="w-sk l1"></i></span><i class="w-sk end"></i></div>{/each}
    </div>
  </main>
</div>

<style>
  .hero {
    position: relative;
    isolation: isolate;
    overflow: hidden;
    padding: max(16px, var(--safe-top)) 16px 48px;
    background: var(--w-hero);
    text-align: center;
  }
  .hero::before {
    content: '';
    position: absolute;
    inset: 0;
    z-index: -2;
    background:
      radial-gradient(110% 62% at 50% -6%, var(--w-hero-hi), transparent 74%),
      linear-gradient(transparent 40%, var(--w-hero-lo));
  }
  .hero .w-sk {
    background-color: color-mix(in srgb, var(--w-on-hero) 16%, transparent);
    background-image: linear-gradient(100deg, transparent 30%, color-mix(in srgb, var(--w-on-hero) 16%, transparent) 50%, transparent 70%);
  }
  .bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 44px;
  }
  .mark {
    width: 132px;
    height: 32px;
    border-radius: 10px;
  }
  .round {
    width: 40px;
    height: 40px;
    border-radius: 50%;
  }
  .label {
    width: 128px;
    height: 14px;
    margin: 23px auto 0;
  }
  .stage {
    position: relative;
    display: block;
  }
  .figure {
    width: 168px;
    height: 64px;
    margin: 14px auto 0;
    border-radius: 16px;
  }
  .chip {
    width: 136px;
    height: 32px;
    margin: 18px auto 0;
    border-radius: 16px;
  }
  .acts {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 8px;
    margin: 26px 4px 0;
  }
  .act {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
  }
  .disc {
    width: 52px;
    height: 52px;
    border-radius: 50%;
    background: color-mix(in srgb, var(--w-on-hero) 15%, transparent);
    opacity: 0.7;
  }
  .cap {
    width: 56px;
    height: 10px;
    margin-top: 3px;
  }
  .sheet {
    position: relative;
    margin-top: -28px;
    padding: 20px 16px 24px;
    border-radius: 28px 28px 0 0;
    background: var(--bg);
  }
  .sq {
    width: 40px;
    height: 40px;
    border-radius: 12px;
  }
  .sm {
    width: 30px;
    height: 30px;
  }
  .l1 {
    width: 52%;
    height: 14px;
  }
  .l2 {
    width: 84%;
    height: 12px;
    margin-top: 10px;
  }
  .end {
    width: 72px;
    height: 14px;
  }
  .k {
    width: 56%;
    height: 12px;
  }
  .v {
    width: 48%;
    height: 22px;
    margin-top: auto;
  }
  .n {
    width: 100%;
    height: 6px;
    margin-top: 12px;
  }
</style>
