<script lang="ts">
  // Главная без живой подписки под сценой: как подключиться тремя шагами (только без подписки), тарифы строками
  // с ценой короткого срока и честная подпись, что VPN включается в приложении.
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { TariffView } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { shortestPeriod } from '../../../model/choice'
  import Icon from '../ui/Icon.svelte'
  import Plan from '../ui/Plan.svelte'

  interface Props {
    tariffs: TariffView[] | null
    lang: string
    /** Шаги «Как подключиться»: у кого подписки ещё не было. */
    steps: boolean
    /** Бесплатный пробный период доступен: первый шаг про него. */
    trial: boolean
  }
  let { tariffs, lang, steps, trial }: Props = $props()
  const t = useT()
  const { router } = useApp()
  const FIRST = { trial: ['app.aura_step_trial', 'app.aura_step_trial_hint'], buy: ['app.aura_step_buy', 'app.aura_step_buy_hint'] } as const
  const REST = [
    ['app.aura_step_app', 'app.aura_step_app_hint'],
    ['app.aura_step_add', 'app.aura_step_add_hint'],
  ] as const
  const list = $derived([trial ? FIRST.trial : FIRST.buy, ...REST])
</script>

{#if steps}
  <h2 class="au-sec">{$t('app.aura_how')}</h2>
  <ol class="au-group">
    {#each list as [title, hint], i (title)}
      <li class="au-row">
        <span class="au-ico n">{i + 1}</span>
        <span class="txt"><span class="t">{$t(title)}</span><span class="s">{$t(hint)}</span></span>
      </li>
    {/each}
  </ol>
{/if}

{#if tariffs && tariffs.length > 0}
  <h2 class="au-sec">{$t('app.aura_plans')}</h2>
  <ul class="au-group">
    {#each tariffs as x (x.id)}
      {@const p = shortestPeriod(x.periods)}
      <li>
        <button class="au-row" type="button" onclick={() => router.go(`/buy/${x.id}`)}>
          <span class="au-ico sq plan"><Plan devices={x.devices} /></span>
          <span class="txt"><span class="t">{x.name}</span><span class="s">{x.devices > 0 ? $t('app.aura_devices_n', { n: x.devices }) : $t('app.aura_devices_any')}</span></span>
          {#if p}<span class="end"><span class="t">{money($t, p.price, lang)}</span><span class="s">{$t('app.buy_days', { days: p.days })}</span></span>{/if}
          <Icon name="chev" size={18} stroke={2} />
        </button>
      </li>
    {/each}
  </ul>
  <p class="au-note">{$t('app.aura_vpn_note')}</p>
{/if}

<style>
  .plan {
    color: var(--hint);
  }
  .au-row :global(.au-i:last-child) {
    color: color-mix(in srgb, var(--hint) 70%, transparent);
  }
</style>
