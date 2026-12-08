<script lang="ts">
  // Тарифы списком на выбор: отметка, имя и устройства (свой тариф словами), цена самого короткого срока справа.
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { TariffView } from '../../../../lib/types.gen'
  import { shortestPeriod } from '../../../model/choice'
  import { termText } from '../view'

  interface Props {
    tariffs: TariffView[]
    selected: number
    /** Тариф абонента сейчас: подпись «ваш тариф». */
    own?: number
    lang: string
    onpick: (id: number) => void
  }
  let { tariffs, selected, own = 0, lang, onpick }: Props = $props()
  const t = useT()
</script>

<div class="au-group opts" role="radiogroup" aria-label={$t('app.buy_title')}>
  {#each tariffs as x (x.id)}
    {@const p = shortestPeriod(x.periods)}
    {@const devs = x.devices > 0 ? $t('app.aura_devices_n', { n: x.devices }) : $t('app.aura_devices_any')}
    <button class="au-row opt" class:on={x.id === selected} role="radio" aria-checked={x.id === selected} type="button" onclick={() => onpick(x.id)}>
      <i class="au-radio" class:on={x.id === selected} aria-hidden="true"></i>
      <span class="txt">
        <span class="t">{x.name}</span>
        <span class="s">{devs}{#if x.id === own}, <span class="own">{$t('app.aura_your_plan')}</span>{/if}</span>
      </span>
      {#if p}<span class="end"><span class="t">{money($t, p.price, lang)}</span><span class="s">{$t('app.aura_for_term', { term: termText($t, p.days) })}</span></span>{/if}
    </button>
  {/each}
</div>

<style>
  .opt {
    min-height: 68px;
  }
  .opt + .opt::before {
    left: 50px;
  }
  .opt .txt .t {
    font-size: 17px;
    font-weight: 600;
    letter-spacing: -0.015em;
  }
  .end .t {
    font-weight: 600;
  }
  .own {
    color: var(--link-on-tone);
  }
</style>
