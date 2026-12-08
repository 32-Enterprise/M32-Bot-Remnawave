<script lang="ts">
  // Счётчик мест тарифа: занято из скольких, сколько свободно, полоса клетками. Без лимита только число.
  import { useT } from '../../../../lib/context'

  interface Props {
    used: number
    /** Мест по тарифу; 0 без лимита. */
    max: number
  }
  let { used, max }: Props = $props()
  const t = useT()
  const free = $derived(Math.max(max - used, 0))
</script>

<section class="meter au-rise au-d1" aria-label={$t('app.devices_title')}>
  <div class="top">
    <p class="big num"><b>{used}</b>{#if max > 0}<span>{$t('app.aura_of', { max })}</span>{/if}</p>
    <p class="hint">{max > 0 ? $t('app.aura_slots_free', { n: free }) : $t('app.aura_devices_any')}</p>
  </div>
  {#if max > 0 && max <= 10}
    <div class="cells" style:--n={max} aria-hidden="true">
      {#each { length: max }, i (i)}<i class:on={i < used}></i>{/each}
    </div>
  {/if}
</section>

<style>
  .meter {
    margin-top: 20px;
    padding: 18px 16px 16px;
    border-radius: var(--au-r-card);
    background: radial-gradient(90% 120% at 100% 0%, color-mix(in srgb, var(--accent) 12%, transparent), transparent 60%), var(--surface);
    box-shadow: var(--au-raise);
  }
  .top {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
  }
  .big {
    display: flex;
    align-items: baseline;
    gap: 6px;
  }
  .big b {
    font-size: 44px;
    line-height: 1;
    font-weight: 560;
    letter-spacing: -0.045em;
  }
  .big span {
    font-size: 18px;
    color: var(--hint);
  }
  .hint {
    color: var(--hint);
    font-size: 14px;
  }
  .cells {
    --n: 5;
    display: grid;
    grid-template-columns: repeat(var(--n), 1fr);
    gap: 6px;
    margin-top: 16px;
  }
  .cells i {
    height: 10px;
    border-radius: 5px;
    background: color-mix(in srgb, var(--text) 9%, transparent);
  }
  .cells i.on {
    background: var(--au-fill);
    box-shadow: inset 0 1px 0 color-mix(in srgb, white 22%, transparent);
  }
</style>
