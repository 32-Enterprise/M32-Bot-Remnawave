<script lang="ts">
  import type { AdminUserCard } from '../lib/types.gen'
  import { dt } from './format'
  import type { Act, ActMode } from './UserActs.svelte'
  import type { CardView } from './userCardView'

  // Вкладка «Обзор» карточки абонента: подписка, автоплатёж, баланс и профиль подписью и значением.
  let {
    card,
    view,
    grant,
    act,
    open,
  }: { card: AdminUserCard; view: CardView; grant: boolean; act: Act; open: (m: ActMode) => void } = $props()

  const s = $derived(view.sub)
</script>

<section aria-labelledby="u-sub">
  <h2 id="u-sub">Подписка</h2>
  <dl>
    {#if s}
      <dt>Тариф</dt>
      <dd>{s.tariff}</dd>
      <dt>Действует до</dt>
      <dd>
        <span class="num">{s.until}</span><span class="muted">{s.left}</span>
        <span class="meter" aria-hidden="true"><i style:width="{Math.round(s.share * 100)}%"></i></span>
      </dd>
      <dt>Трафик</dt>
      <dd class="num">{s.traffic}</dd>
      <dt>Устройств</dt>
      <dd class="num">{s.devices}</dd>
      {#if s.grace}<dt>Мягкий доступ</dt><dd>до {s.grace}</dd>{/if}
      {#if s.queued}<dt>Ждёт смена</dt><dd class="wrap">{s.queued}</dd>{/if}
      {#each s.extras as x (x)}<dt>Докуплено</dt><dd>{x}</dd>{/each}
      {#if s.imported}<dt>Перенос</dt><dd class="wrap">{s.imported}</dd>{/if}
      <dt>Продление</dt>
      <dd>{s.autoRenew}</dd>
    {:else}
      <dt>Тариф</dt>
      <dd class="muted">подписки нет</dd>
    {/if}
    <dt>Автоплатёж</dt>
    <dd>
      <span class="grow">{view.consents[0]?.title ?? 'согласий нет'}</span>
      {#if grant && view.hasLiveConsent}<button type="button" class="link" onclick={() => act('recurring/off', {}, 'Автоплатёж отключён')}>Отключить</button
        >{/if}
    </dd>
    <dt>Баланс</dt>
    <dd>
      <span class="grow num">{view.balance}</span>
      {#if grant}<button type="button" class="link" onclick={() => open('money')}>Начислить</button>{/if}
    </dd>
  </dl>
</section>

<section aria-labelledby="u-prof">
  <h2 id="u-prof">Профиль</h2>
  <dl>
    <dt>Telegram ID</dt>
    <dd class="mono">{card.tg_id || 'нет'}</dd>
    <dt>Почта</dt>
    <dd class="wrap">
      {card.email || 'нет'}{#if card.email && card.mail_off}, отписан от напоминаний{:else if card.email && card.notify_mail}, письма включены{/if}
    </dd>
    <dt>Язык</dt>
    <dd>{view.lang}</dd>
    <dt>Регистрация</dt>
    <dd>{dt(card.created_at)}</dd>
    <dt>Пришёл</dt>
    <dd>{view.came}</dd>
    <dt>Пригласил</dt>
    <dd class="mono">{card.referrer_tg || 'никто'}</dd>
  </dl>
</section>

<style>
  section + section {
    margin-top: 28px;
  }
  h2 {
    margin: 0 0 8px;
  }
  dl {
    display: grid;
    grid-template-columns: 128px minmax(0, 1fr);
    margin: 0;
    font-size: 13px;
  }
  dt,
  dd {
    min-height: 36px;
    padding: 8px 0;
    border-top: 1px solid var(--rule-2);
  }
  dt {
    color: var(--ink-3);
  }
  dd {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px 8px;
    min-width: 0;
    margin: 0;
  }
  dd.wrap {
    overflow-wrap: anywhere;
  }
  .grow {
    flex: 1;
    min-width: 0;
  }
  .meter {
    position: relative;
    flex: 1 0 100%;
    height: 4px;
    margin-top: 4px;
    border-radius: 2px;
    background: var(--n4);
    overflow: hidden;
  }
  .meter i {
    position: absolute;
    top: 0;
    bottom: 0;
    left: 0;
    border-radius: 2px;
    background: var(--link);
  }
</style>
