<script lang="ts">
  // Тарифы строками на выбор: значок мест, имя (свой тариф с меткой), устройства, цена самого короткого срока.
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { TariffView } from '../../../../lib/types.gen'
  import { shortestPeriod } from '../../../model/choice'
  import Plan from '../ui/Plan.svelte'
  import { termText } from '../view'

  interface Props {
    tariffs: TariffView[]
    selected: number
    /** Тариф абонента сейчас: метка «ваш тариф». */
    own?: number
    lang: string
    onpick: (id: number) => void
  }
  let { tariffs, selected, own = 0, lang, onpick }: Props = $props()
  const t = useT()
</script>

<div class="opts" role="radiogroup" aria-label={$t('app.buy_title')}>
  {#each tariffs as x (x.id)}
    {@const p = shortestPeriod(x.periods)}
    <button class="opt au-press" class:on={x.id === selected} role="radio" aria-checked={x.id === selected} type="button" onclick={() => onpick(x.id)}>
      <span class="au-ico sq plan"><Plan devices={x.devices} /></span>
      <span class="txt">
        <span class="t">{x.name}{#if x.id === own}<span class="tag">{$t('app.aura_your_plan')}</span>{/if}</span>
        <span class="s">{x.devices > 0 ? $t('app.aura_devices_n', { n: x.devices }) : $t('app.aura_devices_any')}</span>
      </span>
      {#if p}<span class="end"><span class="t">{money($t, p.price, lang)}</span><span class="s">{termText($t, p.days)}</span></span>{/if}
    </button>
  {/each}
</div>

<style>
  .opts {
    display: grid;
    gap: 8px;
  }
  .opt {
    appearance: none;
    position: relative;
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 68px;
    padding: 12px 16px 12px 14px;
    border: 0;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
    color: var(--text);
    font: inherit;
    text-align: left;
  }
  .txt {
    flex: 1;
    min-width: 0;
  }
  .t {
    display: block;
    font-size: 17px;
    font-weight: 600;
    letter-spacing: -0.015em;
  }
  .s {
    display: block;
    margin-top: 2px;
    font-size: 13px;
    color: var(--hint);
  }
  .end {
    flex: none;
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  .plan {
    color: var(--hint);
  }
  /* Выбранное подсвечено: обводка акцентом и свет изнутри слева. */
  .on {
    background:
      radial-gradient(120% 140% at 0% 50%, color-mix(in srgb, var(--accent) 14%, transparent), transparent 60%),
      var(--surface);
    box-shadow: inset 0 0 0 2px var(--accent);
  }
  .on .plan {
    background: var(--au-tint-2);
    color: var(--link-on-tone);
  }
  .tag {
    display: inline-block;
    vertical-align: 2px;
    margin-left: 8px;
    padding: 2px 7px;
    border-radius: 6px;
    background: var(--au-tint);
    color: var(--link-on-tone);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.01em;
  }
</style>
