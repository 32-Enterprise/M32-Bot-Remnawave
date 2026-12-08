<script lang="ts">
  import type { HomeKind } from '../app/model/home'
  import { PREVIEW_STATES, PREVIEW_WIDTHS } from './customView'
  import Icon from './ui/Icon.svelte'

  // Переключатели превью своего дизайна над телефоном: состояние подписки примера, тема и ширина экрана.
  let {
    kind = $bindable(),
    scheme = $bindable(),
    width = $bindable(),
  }: { kind: HomeKind; scheme: 'light' | 'dark'; width: number } = $props()
</script>

<div class="tools" role="group" aria-label="Превью своего дизайна">
  <select aria-label="Состояние подписки примера" value={kind} onchange={(e) => (kind = e.currentTarget.value as HomeKind)}>
    {#each PREVIEW_STATES as s (s.kind)}<option value={s.kind}>{s.title}</option>{/each}
  </select>
  <div class="seg" role="group" aria-label="Тема">
    <button type="button" aria-pressed={scheme === 'light'} aria-label="Светлая тема" title="Светлая тема" onclick={() => (scheme = 'light')}><Icon name="sun" size={14} /></button>
    <button type="button" aria-pressed={scheme === 'dark'} aria-label="Тёмная тема" title="Тёмная тема" onclick={() => (scheme = 'dark')}><Icon name="moon" size={14} /></button>
  </div>
  <div class="seg" role="group" aria-label="Ширина экрана, точки">
    {#each PREVIEW_WIDTHS as w (w)}
      <button type="button" aria-pressed={width === w} title="Экран шириной {w} точек" onclick={() => (width = w)}>{w}</button>
    {/each}
  </div>
</div>

<style>
  .tools {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: center;
    gap: 8px;
    margin-bottom: 16px;
  }
  select {
    width: 148px;
  }
  .seg button {
    display: inline-flex;
    align-items: center;
    padding: 0 9px;
    font-variant-numeric: tabular-nums;
  }
</style>
