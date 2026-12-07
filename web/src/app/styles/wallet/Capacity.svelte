<script lang="ts">
  // Места подписки: занято из предела крупно, справа сколько свободно, под ними шкала по месту на деление.
  // Без предела только число и «без лимита».
  import { useT } from '../../../lib/context'

  interface Props {
    used: number
    /** Предел устройств; 0: без лимита. */
    max: number
  }
  let { used, max }: Props = $props()
  const t = useT()
  const free = $derived(Math.max(max - used, 0))
</script>

<div class="cap w-rise d1">
  <div class="line">
    <span class="w-big w-num">{used}{#if max > 0}{' '}<small>{$t('app.wallet_of', { max })}</small>{/if}</span>
    <span class="say">{max === 0 ? $t('app.wallet_devices_any') : free > 0 ? $t('app.wallet_free_places', { n: free }) : $t('app.wallet_no_places')}</span>
  </div>
  {#if max > 0 && max <= 10}
    <span class="w-meter" style:--n={max} aria-hidden="true">
      {#each { length: max }, i (i)}<i class:on={i < used}></i>{/each}
    </span>
  {/if}
</div>

<style>
  .cap {
    margin: 0 4px 24px;
  }
  .line {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
  }
  .say {
    font-size: 15px;
    line-height: 20px;
    color: var(--hint);
    text-align: right;
  }
  .w-meter {
    margin-top: 12px;
  }
  .w-meter i {
    height: 8px;
    border-radius: 4px;
  }
</style>
