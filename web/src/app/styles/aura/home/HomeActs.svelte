<script lang="ts">
  // Действия под циферблатом. С подпиской: круги прямо на сцене с подписью под кругом, главное залито цветом бренда
  // (orbsOf). Без подписки: большая кнопка главного действия модели (пробный или купить) и «Выбрать тариф» с ценой «от».
  import { useT } from '../../../../lib/context'
  import { haptic, openChat } from '../../../../lib/telegram'
  import { money } from '../../../../lib/texts'
  import type { MeResponse, TariffView } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { lowestPrice } from '../../../model/buy.svelte'
  import { homeActions, type HomeAction } from '../../../model/home'
  import { supportLink } from '../../../model/sections'
  import type { FreeTrial } from '../../../model/trial.svelte'
  import Icon from '../ui/Icon.svelte'
  import type { AuraIcon } from '../ui/icons'
  import { orbsOf, type Orb } from '../view'

  interface Props {
    me: MeResponse
    tariffs: TariffView[] | null
    trial: FreeTrial
  }
  let { me, tariffs, trial }: Props = $props()
  const t = useT()
  const app = useApp()

  const ICON: Record<Orb['kind'], AuraIcon> = { connect: 'plusc', renew: 'renew', buy: 'renew', topup: 'wallet', gift: 'gift', support: 'chat' }
  const acts = $derived(homeActions(me))
  const main = $derived(acts.find((a) => a.main))
  const orbs = $derived(orbsOf(me, main))
  const from = $derived(tariffs ? lowestPrice(tariffs) : null)

  function act(a: HomeAction) {
    if (a.kind === 'trial') return void trial.start()
    haptic(app.tg, 'light')
    app.router.go(a.to)
  }

  function orb(o: Orb) {
    haptic(app.tg, 'light')
    if (o.kind === 'support') openChat(app.tg, app.win, supportLink(me))
    else app.router.go(o.to)
  }
</script>

{#if me.sub}
  <nav class="actions" aria-label={$t('app.aura_actions')} style:--n={orbs.length}>
    {#each orbs as o, i (o.kind)}
      <button class="act au-rise au-d{4 + Math.min(i, 1)}" class:lead={o.lead} type="button" onclick={() => orb(o)}>
        <span class="orb"><Icon name={ICON[o.kind]} stroke={1.85} /></span>{$t(o.key)}
      </button>
    {/each}
  </nav>
{:else}
  <div class="actions cta au-rise au-d4">
    {#each acts as a (a.kind)}
      <button class="btn wide" class:soft={!a.main} type="button" disabled={a.kind === 'trial' && trial.busy} onclick={() => act(a)}>
        {a.price === undefined ? $t(a.key) : $t(a.key, { price: money($t, a.price, me.lang) })}
      </button>
    {/each}
    {#if main?.kind !== 'buy'}
      <button class="btn wide ghost" type="button" onclick={() => app.router.go('/buy')}>
        {$t('app.aura_pick_plan')}{#if from !== null}<span class="from num">{$t('app.home_price_from', { price: money($t, from, me.lang) })}</span>{/if}
      </button>
    {/if}
    {#if trial.failure}<p class="error" role="alert">{trial.failure}</p>{/if}
    {#if trial.channel}
      <button class="btn wide ghost" type="button" onclick={() => openChat(app.tg, app.win, trial.channel)}>{$t('app.trial_channel')}</button>
    {/if}
  </div>
{/if}

<style>
  .actions {
    --n: 4;
    display: grid;
    grid-template-columns: repeat(var(--n), 1fr);
    gap: 4px;
    margin-top: 22px;
  }
  /* Коробок нет: подпись не упирается в края, касание по всей колонке, не меньше 76 px в высоту. */
  .act {
    appearance: none;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 2px 0 4px;
    border: 0;
    background: transparent;
    color: var(--text);
    font: 500 13px/1.2 var(--font);
    letter-spacing: -0.01em;
    cursor: pointer;
    touch-action: manipulation;
  }
  .orb {
    width: 54px;
    height: 54px;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: var(--surface);
    color: var(--link);
    box-shadow: var(--au-raise);
    transition: transform 160ms var(--au-ease), background-color 160ms var(--au-ease);
  }
  .lead .orb {
    background: var(--au-fill);
    color: var(--au-on-fill);
    box-shadow: inset 0 1px 0 color-mix(in srgb, white 26%, transparent);
  }
  .act:active .orb {
    transform: scale(0.94);
    background: var(--surface-2);
  }
  .lead:active .orb {
    background: color-mix(in oklab, var(--au-fill), black 12%);
  }
  .act:focus-visible {
    outline: none;
  }
  .act:focus-visible .orb {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  :global([data-theme='dark']) .orb {
    background: color-mix(in oklab, var(--text) 5%, var(--surface));
  }
  :global([data-theme='dark']) .lead .orb {
    background: var(--au-fill);
  }
  .cta {
    grid-template-columns: 1fr;
    margin-top: 24px;
  }
  .from {
    margin-left: 8px;
    color: var(--hint);
    font-weight: 400;
  }
  .error {
    text-align: center;
  }
</style>
