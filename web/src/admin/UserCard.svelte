<script lang="ts">
  import type { AdminUserCard } from '../lib/types.gen'
  import { ApiError, api, errText } from './api'
  import { dt } from './format'
  import { can } from './menu'
  import { repeatKey } from './repeatKey'
  import { session } from './session.svelte'
  import { cardView } from './usersView'
  import type { PayRow } from './paymentsView'
  import PayActions from './PayActions.svelte'
  import DangerZone from './ui/DangerZone.svelte'
  import Field from './ui/Field.svelte'
  import Money from './ui/Money.svelte'
  import Note from './ui/Note.svelte'
  import Pill from './ui/Pill.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Stats from './ui/Stats.svelte'
  import Table from './ui/Table.svelte'

  let { id }: { id: number } = $props()

  let card = $state<AdminUserCard | null>(null)
  let error = $state('')
  let note = $state('')
  let amount = $state<number | null>(null)
  let comment = $state('')
  let days = $state('30')
  let why = $state('') // причина бана или разбана
  let text = $state('')

  const view = $derived(card ? cardView(card) : null)
  // Кнопки по правам из /api/admin/me: сайт только прячет, каждое действие проверяет сервер.
  const may = $derived({
    grant: session.me ? can(session.me, 'grant') : false,
    ban: session.me ? can(session.me, 'ban') : false,
    support: session.me ? can(session.me, 'support') : false,
  })

  async function load() {
    try {
      card = await api<AdminUserCard>('GET', `/users/${id}`)
    } catch (e) {
      error = errText(e)
    }
  }

  // Деньги и дни идут с ключом повтора: повтор после обрыва связи не начислит второй раз.
  const keys = repeatKey()

  // act выполняет действие, показывает итог и перечитывает карточку. keyed: тело несёт ключ повтора.
  async function act(path: string, body: object, done: string, keyed = false): Promise<boolean> {
    error = ''
    note = ''
    const send = keyed ? { ...body, key: keys.for(path, body) } : body
    try {
      await api('POST', `/users/${id}/${path}`, send)
      if (keyed) keys.done(path, body)
      note = done
      await load()
      return true
    } catch (e) {
      if (keyed && e instanceof ApiError) keys.done(path, body)
      error = errText(e)
      return false
    }
  }

  function money(sign: 1 | -1) {
    if (amount === null || amount <= 0) {
      error = 'Сумма: число рублей, например 100 или 50,5'
      return
    }
    void act('balance', { amount: sign * amount, comment }, sign > 0 ? 'Начислено' : 'Списано', true)
  }

  async function send(e: Event) {
    e.preventDefault()
    if (await act('message', { text }, 'Отправлено')) text = ''
  }

  $effect(() => {
    void load()
  })
</script>

{#snippet payActions(p: PayRow)}
  {#if p.canConfirm || p.canRefund}<PayActions {p} ondone={(n, e) => ((note = n), (error = e), void load())} />{/if}
{/snippet}
{#snippet payState(p: PayRow)}<Pill tone={p.tone}>{p.status}</Pill>{/snippet}
{#snippet minus(r: { amount: string; minus: boolean })}<span class:err={r.minus}>{r.amount}</span>{/snippet}

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if card && view}
  <ScreenHead title={view.title} note={view.status}>
    {#snippet action()}<a href="#/users">К списку</a>{/snippet}
  </ScreenHead>
  {#if note}<p class="ok" role="status">{note}</p>{/if}
  {#if view.flags.length}<Note tone="warn">{view.flags.join(', ')}</Note>{/if}

  <Stats
    items={[
      { label: 'Баланс', value: view.balance },
      { label: 'Подписка до', value: view.sub ? view.sub.until : 'нет' },
      { label: 'Трафик', value: view.sub ? view.sub.traffic : '-' },
      { label: 'Устройств', value: view.sub ? view.sub.devices : '-' },
    ]}
  />

  <div class="split">
    <section class="box">
      <h2>Подписка</h2>
      {#if view.sub}
        <dl class="kv">
          <dt>Тариф</dt><dd>{view.sub.tariff}</dd>
          <dt>До</dt><dd>{view.sub.until}</dd>
          {#if view.sub.grace}<dt>Мягкий доступ</dt><dd>до {view.sub.grace}</dd>{/if}
          <dt>Автопродление</dt><dd>{view.sub.autoRenew}</dd>
          {#if view.sub.imported}<dt>Перенос</dt><dd>{view.sub.imported}</dd>{/if}
          {#if view.sub.queued}<dt>Ждёт смена тарифа</dt><dd>{view.sub.queued}</dd>{/if}
          {#each view.sub.extras as x (x)}<dt>Докуплено</dt><dd>{x}</dd>{/each}
        </dl>
      {:else}
        <p class="muted">Подписки нет.</p>
      {/if}
    </section>
    <section class="box">
      <h2>Профиль</h2>
      <dl class="kv">
        <dt>Telegram ID</dt><dd>{card.tg_id || '-'}</dd>
        <dt>Почта</dt><dd>{card.email || '-'}{#if card.email && card.mail_off}, отписан от напоминаний{:else if card.email && card.notify_mail}, письма включены{/if}</dd>
        <dt>Язык</dt><dd>{view.lang}</dd>
        <dt>Регистрация</dt><dd>{dt(card.created_at)}</dd>
        <dt>Пригласил</dt><dd>{card.referrer_tg || '-'}</dd>
      </dl>
    </section>
  </div>

  {#if may.grant}
    <section class="box">
      <h2>Деньги и дни</h2>
      <div class="form2">
        <Money bind:kop={amount} label="Сумма" id="amount" />
        <Field label="Комментарий" id="comment" hint="Попадёт в журнал"><input id="comment" bind:value={comment} /></Field>
        <div class="field wide row">
          <button class="primary" onclick={() => money(1)}>Начислить</button>
          <button onclick={() => money(-1)}>Списать</button>
        </div>
        <Field label="Дней подписки" id="days"><input id="days" inputmode="numeric" bind:value={days} /></Field>
        <div class="field row bottom">
          <button onclick={() => act('days', { days: Number(days) }, 'Дни выданы', true)}>Выдать дни</button>
        </div>
      </div>
    </section>
  {/if}

  {#if may.support}
    <section class="box">
      <h2>Сообщение абоненту</h2>
      <form onsubmit={send}>
        <Field label="Текст" id="msg" hint="Уйдёт абоненту в Telegram от имени бота"><textarea id="msg" bind:value={text}></textarea></Field>
        <div class="row"><button class="primary" disabled={!text.trim()}>Отправить</button></div>
      </form>
    </section>
  {/if}

  <section class="box">
    <h2>Устройства</h2>
    {#if view.devices === null}
      <Note tone="warn">{view.devicesNote}</Note>
    {:else if view.devices.length === 0}
      <p class="muted">Нет устройств.</p>
    {:else}
      <ul class="plain">{#each view.devices as d (d)}<li>{d}</li>{/each}</ul>
    {/if}
    {#if may.grant}
      <div class="row">
        <button onclick={() => act('devices/reset', {}, 'Устройства сброшены')}>Сбросить устройства</button>
        <button onclick={() => act('link/revoke', {}, 'Ссылка перевыпущена')}>Перевыпустить ссылку</button>
      </div>
    {/if}
  </section>

  <section class="box">
    <h2>Автоплатёж</h2>
    {#if view.consents.length === 0}
      <p class="muted">Согласий нет.</p>
    {:else}
      <ul class="plain">
        {#each view.consents as x (x.id)}
          <li><strong>{x.title}</strong><br /><small class="muted">{x.when}</small><br /><small class="muted">{x.terms}</small></li>
        {/each}
      </ul>
    {/if}
    {#if may.grant && view.hasLiveConsent}
      <div class="row"><button class="danger" onclick={() => act('recurring/off', {}, 'Автоплатёж отключён')}>Отключить автоплатёж</button></div>
    {/if}
  </section>

  <h2>Движения денег</h2>
  <Table
    rows={view.ledger}
    key={(e) => e.id}
    empty="Движений не было"
    cols={[
      { label: 'Когда', nowrap: true, text: (e) => e.when },
      { label: 'Сумма', num: true, cell: minus },
      { label: 'Причина', text: (e) => e.reason },
      { label: 'Комментарий', text: (e) => e.comment },
    ]}
  />

  <h2>Платежи</h2>
  <Table
    rows={view.payments}
    key={(p) => p.id}
    empty="Платежей не было"
    cols={[
      { label: 'Когда', nowrap: true, text: (p) => p.created },
      { label: 'Касса', text: (p) => p.gateway },
      { label: 'Сумма', num: true, text: (p) => p.amount },
      { label: 'Статус', nowrap: true, cell: payState },
      { label: '', cell: payActions },
    ]}
  />

  <h2>Журнал по абоненту</h2>
  <Table
    rows={view.audit}
    key={(a) => a.id}
    empty="Записей нет"
    cols={[
      { label: 'Когда', nowrap: true, text: (a) => a.when },
      { label: 'Админ', nowrap: true, text: (a) => a.admin },
      { label: 'Действие', text: (a) => a.action },
      { label: 'Подробности', wrap: true, text: (a) => a.details },
    ]}
  />

  {#if may.ban}
    <DangerZone
      title={card.banned ? 'Абонент забанен' : 'Бан'}
      note="Нужна причина, она попадёт в журнал."
    >
      <input aria-label="Причина" placeholder="Причина, попадёт в журнал" bind:value={why} />
      {#if card.banned}
        <button disabled={!why.trim()} onclick={() => act('unban', { comment: why }, 'Разбанен')}>Разбанить</button>
      {:else}
        <button class="danger" disabled={!why.trim()} onclick={() => act('ban', { comment: why }, 'Забанен')}>Забанить</button>
      {/if}
    </DangerZone>
  {/if}
{/if}

<style>
  .plain {
    margin: 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: 8px;
  }
  .bottom {
    align-self: end;
  }
</style>
