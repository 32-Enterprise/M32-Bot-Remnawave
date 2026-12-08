<script lang="ts">
  // Пустой список устройств: что будет, когда подключите, кнопка подключения и сколько позволяет тариф.
  import { useT } from '../../../../lib/context'
  import { useApp } from '../../../context'

  interface Props {
    /** Мест по тарифу; 0 без лимита или без подписки. */
    max: number
  }
  let { max }: Props = $props()
  const t = useT()
  const { router } = useApp()
</script>

<section class="empty au-rise au-d1">
  <h2>{$t('app.aura_devices_empty')}</h2>
  <p>{$t('app.aura_devices_empty_hint')}</p>
  <button class="btn wide" type="button" onclick={() => router.go('/connect')}>{$t('app.aura_add_device')}</button>
  {#if max > 0}<p class="limit">{$t('app.aura_devices_limit', { n: max })}</p>{/if}
</section>

<style>
  .empty {
    margin-top: 32px;
    padding: 0 4px;
  }
  h2 {
    font-size: 22px;
    line-height: 1.2;
    font-weight: 600;
    letter-spacing: -0.025em;
  }
  p {
    max-width: 34ch;
    margin-top: 8px;
    color: var(--hint);
    font-size: 15px;
    line-height: 1.45;
    text-wrap: pretty;
  }
  .btn {
    margin-top: 24px;
  }
  .limit {
    margin-top: 12px;
    font-size: 13px;
  }
</style>
