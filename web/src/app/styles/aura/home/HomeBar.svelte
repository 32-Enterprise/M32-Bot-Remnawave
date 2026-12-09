<script lang="ts">
  // Свой ряд под кнопками Telegram: иконка и название сервиса слева, справа баланс с «+» (пополнить), а без подписки
  // поддержка. Выключенного раздела нет.
  import { useT } from '../../../../lib/context'
  import { openChat } from '../../../../lib/telegram'
  import { money } from '../../../../lib/texts'
  import type { MeResponse } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { featureOn, supportLink, supportOn } from '../../../model/sections'
  import Logo from '../../../ui/Logo.svelte'
  import Icon from '../ui/Icon.svelte'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()
  const app = useApp()

  const balance = $derived(featureOn(me.features, 'balance'))
  const support = $derived(supportOn(me))
  // Без подписки важнее помощь, чем пустой баланс.
  const showSupport = $derived(support && (!me.sub || !balance))
</script>

<header class="bar au-rise">
  <div class="brand"><Logo size={30} /><span class="name">{me.app_name}</span></div>
  {#if showSupport}
    <button class="au-icon-btn au-press" type="button" aria-label={$t('app.tile_support')} onclick={() => openChat(app.tg, app.win, supportLink(me))}>
      <Icon name="chat" size={20} />
    </button>
  {:else if balance}
    {@const sum = money($t, me.balance, me.lang)}
    <button class="pill au-press" type="button" aria-label={$t('app.aura_balance_topup', { amount: sum })} onclick={() => app.router.go('/topup')}>
      <span class="num">{sum}</span>
      <span class="plus"><Icon name="plus" size={16} stroke={2} /></span>
    </button>
  {/if}
</header>

<style>
  .bar {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 52px;
  }
  .brand {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .name {
    overflow: hidden;
    font-size: 17px;
    font-weight: 600;
    letter-spacing: -0.015em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .pill {
    position: relative;
    appearance: none;
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 40px;
    padding: 0 8px 0 14px;
    border: 0;
    border-radius: 20px;
    background: var(--au-veil-1);
    box-shadow: inset 0 0 0 1px var(--au-hair);
    color: var(--text);
    font: 550 15px/1 var(--font);
  }
  .pill::after {
    content: '';
    position: absolute;
    inset: -4px;
  }
  .plus {
    width: 24px;
    height: 24px;
    display: grid;
    place-items: center;
    border-radius: 12px;
    background: var(--au-fill);
    color: var(--au-on-fill);
  }
</style>
