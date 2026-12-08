<script lang="ts">
  // Главная без живой подписки под сценой: тарифы прайсом (имя и устройства слева, цена короткого срока справа,
  // вся строка ведёт к покупке) и честная подпись, что VPN включается в приложении. Как подключиться, говорит
  // экран подключения, когда подписка уже есть.
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { TariffView } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { shortestPeriod } from '../../../model/choice'
  import { termText } from '../view'

  interface Props {
    tariffs: TariffView[] | null
    lang: string
  }
  let { tariffs, lang }: Props = $props()
  const t = useT()
  const { router } = useApp()
</script>

{#if tariffs && tariffs.length > 0}
  <h2 class="au-sec">{$t('app.aura_plans')}</h2>
  <ul class="au-group">
    {#each tariffs as x (x.id)}
      {@const p = shortestPeriod(x.periods)}
      <li>
        <button class="au-row" type="button" onclick={() => router.go(`/buy/${x.id}`)}>
          <span class="txt"><span class="t">{x.name}</span><span class="s">{x.devices > 0 ? $t('app.aura_devices_n', { n: x.devices }) : $t('app.aura_devices_any')}</span></span>
          {#if p}<span class="end"><span class="t">{money($t, p.price, lang)}</span><span class="s">{$t('app.aura_for_term', { term: termText($t, p.days) })}</span></span>{/if}
        </button>
      </li>
    {/each}
  </ul>
  <p class="au-note">{$t('app.aura_vpn_note')}</p>
{/if}

<style>
  .end .t {
    font-weight: 600;
  }
</style>
