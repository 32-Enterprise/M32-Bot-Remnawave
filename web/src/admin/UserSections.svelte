<script lang="ts">
  import type { AdminUserCard } from '../lib/types.gen'
  import { dt } from './format'
  import PayActions from './PayActions.svelte'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'
  import Pill from './ui/Pill.svelte'
  import type { Act, ActMode } from './UserActs.svelte'
  import type { CardView } from './userCardView'

  // Разделы карточки абонента под действиями: подписка, профиль, устройства, платежи, движения денег и журнал.
  let {
    card,
    view,
    grant,
    act,
    open,
    ondone,
  }: { card: AdminUserCard; view: CardView; grant: boolean; act: Act; open: (m: ActMode) => void; ondone: (note: string, error: string) => void } =
    $props()

  const s = $derived(view.sub)
</script>

<section class="dsec">
  <h2>Подписка</h2>
  {#if s}
    <div class="kv"><span>Тариф</span><span class="v">{s.tariff}</span></div>
    <div class="kv"><span>Действует до</span><span class="v"><b class="num">{s.until}</b><span class="muted">{s.left}</span></span></div>
    <div class="meter" aria-hidden="true"><i style:width="{Math.round(s.share * 100)}%"></i></div>
    <div class="kv"><span>Трафик</span><span class="v num">{s.traffic}</span></div>
    <div class="kv"><span>Устройств</span><span class="v num">{s.devices}</span></div>
    {#if s.grace}<div class="kv"><span>Мягкий доступ</span><span class="v">до {s.grace}</span></div>{/if}
    {#if s.queued}<div class="kv"><span>Ждёт смена</span><span class="v wrap">{s.queued}</span></div>{/if}
    {#each s.extras as x (x)}<div class="kv"><span>Докуплено</span><span class="v">{x}</span></div>{/each}
    {#if s.imported}<div class="kv"><span>Перенос</span><span class="v wrap">{s.imported}</span></div>{/if}
    <div class="kv"><span>Продление</span><span class="v">{s.autoRenew}</span></div>
  {:else}
    <p class="muted">Подписки нет.</p>
  {/if}
  <div class="kv">
    <span>Автоплатёж</span><span class="v"
      ><span class="grow">{view.consents[0]?.title ?? 'согласий нет'}</span>{#if grant && view.hasLiveConsent}<button
          type="button"
          class="lk"
          onclick={() => act('recurring/off', {}, 'Автоплатёж отключён')}>Отключить</button
        >{/if}</span
    >
  </div>
  <div class="kv">
    <span>Баланс</span><span class="v"
      ><span class="grow num">{view.balance}</span>{#if grant}<button type="button" class="lk" onclick={() => open('money')}>Начислить</button>{/if}</span
    >
  </div>
</section>

<section class="dsec">
  <h2>Профиль</h2>
  <div class="kv"><span>Telegram ID</span><span class="v mono">{card.tg_id || 'нет'}</span></div>
  <div class="kv">
    <span>Почта</span><span class="v wrap"
      >{card.email || 'нет'}{#if card.email && card.mail_off}, отписан от напоминаний{:else if card.email && card.notify_mail}, письма включены{/if}</span
    >
  </div>
  <div class="kv"><span>Язык</span><span class="v">{view.lang}</span></div>
  <div class="kv"><span>Регистрация</span><span class="v">{dt(card.created_at)}</span></div>
  <div class="kv"><span>Пригласил</span><span class="v mono">{card.referrer_tg || 'никто'}</span></div>
</section>

<section class="dsec">
  <div class="sec-h">
    <h2>Устройства</h2>
    {#if view.devices}<span class="c">{view.devices.length}{s && s.devices !== 'без лимита' ? ` из ${s.devices}` : ''}</span>{/if}
    {#if grant && view.devices?.length}<button type="button" class="lk more" onclick={() => act('devices/reset', {}, 'Устройства сброшены')}
        >Сбросить все</button
      >{/if}
  </div>
  {#if view.devices === null}
    <Note tone="warn">{view.devicesNote}</Note>
  {:else}
    {#each view.devices as d (d.id)}
      <div class="drow">
        <span class="ic"><Icon name={d.icon} /></span>
        <div class="grow"><b>{d.name}</b>{#if d.note}<small>{d.note}</small>{/if}</div>
      </div>
    {:else}
      <p class="muted">Нет устройств.</p>
    {/each}
  {/if}
</section>

<section class="dsec">
  <div class="sec-h"><h2>Платежи</h2><span class="c">{view.payments.length}</span></div>
  {#each view.payments as p (p.id)}
    <div class="drow">
      <div class="grow"><b>{p.gateway}</b><small>{p.created}</small></div>
      <span class="rt"><span class="amt">{p.amount}</span><Pill tone={p.tone}>{p.status}</Pill></span>
    </div>
    {#if p.canConfirm || p.canRefund}<div class="pay-acts"><PayActions {p} {ondone} /></div>{/if}
  {:else}
    <p class="muted">Платежей не было.</p>
  {/each}
</section>

<section class="dsec">
  <div class="sec-h"><h2>Движения денег</h2><span class="c">{view.ledger.length}</span></div>
  {#each view.ledger as e (e.id)}
    <div class="drow">
      <div class="grow"><b>{e.reason}</b><small>{e.comment ? `${e.comment}, ` : ''}{e.when}</small></div>
      <span class="rt"><span class="amt">{e.amount}</span></span>
    </div>
  {:else}
    <p class="muted">Движений не было.</p>
  {/each}
</section>

{#if view.consents.length}
  <section class="dsec">
    <h2>Согласия на автоплатёж</h2>
    <div class="log">
      {#each view.consents as x (x.id)}
        <div><span class="t">{x.when}</span><span>{x.title}<br /><small class="muted">{x.terms}</small></span></div>
      {/each}
    </div>
  </section>
{/if}

<section class="dsec">
  <h2>Журнал</h2>
  {#if view.audit.length}
    <div class="log">
      {#each view.audit as a (a.id)}
        <div><span class="t">{a.when}</span><span>{a.action}{a.details ? `: ${a.details}` : ''}<small class="muted"> {a.admin}</small></span></div>
      {/each}
    </div>
  {:else}
    <p class="muted">Записей нет.</p>
  {/if}
</section>

<style>
  .dsec {
    padding: 18px 24px 10px;
    border-bottom: 1px solid var(--rule-2);
  }
  .dsec:last-child {
    border-bottom: 0;
  }
  h2 {
    margin: 0 0 8px;
  }
  .sec-h {
    margin-bottom: 8px;
  }
  .sec-h .more {
    margin-left: auto;
  }
  .kv {
    display: grid;
    grid-template-columns: 112px minmax(0, 1fr);
    align-items: center;
    min-height: 34px;
    font-size: 13px;
  }
  .kv > span:first-child {
    color: var(--ink-3);
  }
  .v {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    white-space: nowrap;
  }
  .v.wrap {
    padding-block: 6px;
    white-space: normal;
    overflow-wrap: anywhere;
  }
  .v b {
    font-weight: 500;
  }
  .grow {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .meter {
    position: relative;
    height: 4px;
    margin: 2px 0 8px 112px;
    border-radius: 2px;
    background: var(--fill-2);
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
  .drow {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 46px;
    padding-block: 6px;
    border-top: 1px solid var(--rule-2);
    font-size: 13px;
  }
  .sec-h + .drow {
    border-top: 0;
  }
  .drow b {
    display: block;
    font-weight: 500;
    line-height: 1.25;
  }
  .drow small {
    display: block;
    color: var(--ink-3);
    font-size: 12px;
  }
  .ic {
    display: grid;
    flex: none;
    place-items: center;
    width: 30px;
    height: 30px;
    border-radius: var(--r-s);
    background: var(--fill-2);
    color: var(--ink-2);
  }
  .rt {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-left: auto;
    color: var(--ink-3);
    font-size: 12px;
    text-align: right;
  }
  .amt {
    color: var(--ink);
    font-size: 13px;
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .rt :global(.pill) {
    margin-left: 0;
  }
  .pay-acts {
    padding-bottom: 8px;
  }
  .log {
    display: grid;
    gap: 10px;
    padding: 4px 0 12px;
    color: var(--ink-2);
    font-size: 13px;
  }
  .log div {
    display: grid;
    grid-template-columns: 76px minmax(0, 1fr);
    gap: 8px;
  }
  .log .t {
    padding-top: 1px;
    color: var(--ink-3);
    font: 400 12px var(--code);
  }
  @media (max-width: 760px) {
    .dsec {
      padding-inline: 16px;
    }
  }
</style>
