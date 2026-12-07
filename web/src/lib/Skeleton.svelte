<script lang="ts">
  // Скелет вместо «Загрузка»: серые формы там, где появятся данные. home повторяет главную (герой и лист),
  // block это содержимое экрана: крупный блок и строки. Текст «Загрузка» есть для чтеца экрана.
  import { useT } from './context'

  interface Props {
    kind?: 'home' | 'block'
  }
  let { kind = 'block' }: Props = $props()
  const t = useT()
</script>

<div class="skeleton {kind}" role="status" aria-live="polite">
  <span class="sr">{$t('app.loading')}</span>
  {#if kind === 'home'}
    <div class="hero" aria-hidden="true">
      <i class="bar mark"></i>
      <i class="bar big"></i>
      <i class="bar strip"></i>
    </div>
    <div class="sheet" aria-hidden="true">
      <i class="bar button"></i>
      <div class="pair"><i class="bar"></i><i class="bar"></i></div>
      <i class="bar line"></i>
      <i class="bar line short"></i>
    </div>
  {:else}
    <div class="body" aria-hidden="true">
      <i class="bar block"></i>
      <i class="bar line"></i>
      <i class="bar line"></i>
      <i class="bar line short"></i>
    </div>
  {/if}
</div>

<style>
  .sr {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .bar {
    display: block;
    border-radius: 10px;
    background: var(--surface-2);
    animation: pulse 1.2s ease-in-out infinite alternate;
  }
  .body {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .block {
    height: 132px;
    border-radius: 16px;
  }
  .line {
    height: 52px;
  }
  .short {
    width: 62%;
  }
  .home {
    display: flex;
    flex-direction: column;
    min-height: 100dvh;
  }
  .hero {
    display: flex;
    flex-direction: column;
    gap: 18px;
    padding: calc(max(16px, var(--safe-top)) + 8px) 20px 56px;
    background: var(--accent);
  }
  .hero .bar {
    background: var(--accent-text);
    opacity: 0.22;
    animation-name: pulse-on-accent;
  }
  .mark {
    width: 132px;
    height: 36px;
  }
  .big {
    width: 150px;
    height: 84px;
  }
  .strip {
    height: 10px;
  }
  .sheet {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 14px;
    margin-top: -24px;
    padding: 20px 16px;
    border-radius: 24px 24px 0 0;
    background: var(--surface);
  }
  .button {
    height: 56px;
    border-radius: 16px;
  }
  .pair {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }
  .pair .bar {
    height: 64px;
  }
  @keyframes pulse {
    from {
      opacity: 1;
    }
    to {
      opacity: 0.5;
    }
  }
  @keyframes pulse-on-accent {
    from {
      opacity: 0.22;
    }
    to {
      opacity: 0.12;
    }
  }
</style>
