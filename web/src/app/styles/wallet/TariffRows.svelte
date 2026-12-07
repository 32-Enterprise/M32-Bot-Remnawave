<script lang="ts">
  // Тарифы группой строк: стопка устройств растёт с тарифом, число мест, цена короткого срока. С selected строка
  // выбора с кружком, без него переход дальше со стрелкой.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { PeriodView, TariffView } from '../../../lib/types.gen'
  import { stackIcon } from './icons'
  import I from './I.svelte'

  interface Props {
    tariffs: TariffView[]
    lang: string
    onpick: (x: TariffView) => void
    /** Выбранный тариф: строки с кружком выбора. */
    selected?: number
    /** Тариф абонента: подпись «ваш тариф». */
    own?: number
  }
  let { tariffs, lang, onpick, selected, own }: Props = $props()
  const t = useT()
  const shortest = (ps: PeriodView[]) => ps.reduce<PeriodView | null>((a, p) => (a && a.days <= p.days ? a : p), null)
  const places = (x: TariffView) => (x.devices > 0 ? $t('app.wallet_devices', { n: x.devices }) : $t('app.wallet_devices_any'))
</script>

<section class="w-group" role={selected === undefined ? undefined : 'radiogroup'}>
  {#each tariffs as x, i (x.id)}
    {@const p = shortest(x.periods)}
    <button
      class="w-row big w-tap"
      class:sel={selected === x.id}
      type="button"
      role={selected === undefined ? undefined : 'radio'}
      aria-checked={selected === undefined ? undefined : selected === x.id}
      onclick={() => onpick(x)}
    >
      <span class="w-sq lg"><I name={stackIcon(i)} /></span>
      <span class="w-t"><b>{x.name}</b><small>{own === x.id ? $t('app.wallet_yours', { what: places(x) }) : places(x)}</small></span>
      {#if p}<span class="w-v"><b class="w-num">{money($t, p.price, lang)}</b><small>{$t('app.wallet_per', { days: p.days })}</small></span>{/if}
      {#if selected === undefined}
        <I name="chev" chev />
      {:else}
        <span class="w-radio">{#if selected === x.id}<I name="check" />{/if}</span>
      {/if}
    </button>
  {/each}
</section>
