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
  /* Без карточки: цифра и полоса прямо под заголовком, список ниже несёт свою поверхность. */
  .meter {
    margin-top: 24px;
    padding: 0 4px;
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
    margin-top: 14px;
  }
  .cells i {
    height: 8px;
    border-radius: 4px;
    background: color-mix(in srgb, var(--text) 9%, transparent);
  }
  .cells i.on {
    background: var(--au-fill);
  }
</style>
