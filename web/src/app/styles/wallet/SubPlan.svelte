<script lang="ts">
  // Тариф подписки группой: название с цветной точкой состояния, ниже срок, трафик и места строками.
  import { useT } from '../../../lib/context'
  import { date, devices, traffic } from '../../../lib/texts'
  import type { SubView } from '../../../lib/types.gen'
  import { untilOf } from '../../model/home'
  import I from './I.svelte'

  interface Props {
    sub: SubView
    lang: string
  }
  let { sub, lang }: Props = $props()
  const t = useT()
  const name = $derived(sub.tariff || $t(sub.imported ? 'app.sub_imported' : 'app.sub_trial'))
  const tone = $derived(sub.state === 'expired' ? 'off' : sub.state === 'grace' || sub.ending ? 'warn' : 'ok')
</script>

<section class="w-group w-rise d1">
  <div class="w-row big">
    <span class="w-sq lg"><I name="shield" /></span>
    <span class="w-t"><b>{name}</b><small class="state {tone}">{$t('app.home_status_' + sub.state)}</small></span>
  </div>
  <div class="w-row plain">
    <span class="w-t">{$t('app.sub_until')}</span>
    <span class="w-v quiet"><b>{date(untilOf(sub), lang)}</b></span>
  </div>
  <div class="w-row plain">
    <span class="w-t">{$t('app.sub_traffic')}</span>
    <span class="w-v quiet"><b>{traffic($t, sub.traffic_bytes)}</b></span>
  </div>
  <div class="w-row plain">
    <span class="w-t">{$t('app.sub_devices')}</span>
    <span class="w-v quiet"><b>{devices($t, sub.devices)}</b></span>
  </div>
</section>

<style>
  .state::before {
    content: '';
    display: inline-block;
    width: 8px;
    height: 8px;
    margin: 0 6px 1px 0;
    border-radius: 50%;
    background: var(--ok);
  }
  .state.warn::before {
    background: var(--warn);
  }
  .state.off::before {
    background: var(--danger);
  }
</style>
