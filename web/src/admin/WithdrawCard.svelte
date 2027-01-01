<script lang="ts">
  import type { AdminWithdrawalCard } from '../lib/types.gen'
  import { api, errText } from './api'
  import { place } from './menu'
  import Badge from './ui/Badge.svelte'
  import Dialog from './ui/Dialog.svelte'
  import Field from './ui/Field.svelte'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'
  import { MAX_REASON, reasonError, withdrawCard } from './withdrawalsView'

  // Карточка заявки на вывод в панели справа: кто и сколько просит, реквизиты целиком, деньги абонента за друзей
  // и решение. Перед переводом заявку берут в выплату: после этого абонент её не отменит. «Выплачено» ставят
  // после перевода вне бота, «Отказать» с причиной возвращает сумму на баланс. Решение не отменить, поэтому оба
  // через окно подтверждения. ondone: заявку взяли или решили, список перечитывается.
  // Действие не прошло: карточка перечитывается, чтобы не предлагать кнопки по уже закрытой заявке.
  let { id, ondone }: { id: number; ondone: () => void } = $props()

  let card = $state<AdminWithdrawalCard | null>(null)
  let error = $state('')
  let note = $state('')
  let ask = $state<'' | 'paid' | 'reject'>('')
  let reason = $state('')
  let busy = $state(false)

  const view = $derived(card ? withdrawCard(card) : null)
  const why = $derived(reasonError(reason))

  async function load() {
    try {
      card = await api<AdminWithdrawalCard>('GET', `/withdrawals/${id}`)
    } catch (e) {
      error = errText(e)
    }
  }

  async function take() {
    busy = true
    error = ''
    note = ''
    try {
      await api('POST', `/withdrawals/${id}/take`, {})
      note = 'Заявка в выплате. Переведите деньги и отметьте «Выплачено»'
      ondone()
    } catch (e) {
      error = errText(e)
    }
    await load() // взятую карточка показывает с «Выплачено», закрытую без кнопок
    busy = false
  }

  async function decide() {
    const paid = ask === 'paid'
    busy = true
    error = ''
    note = ''
    try {
      await api('POST', `/withdrawals/${id}/${paid ? 'paid' : 'reject'}`, paid ? {} : { reason })
      note = paid ? 'Отмечено: выплачено. Абонент получил уведомление' : 'Отказано, сумма вернулась абоненту на баланс'
      await load()
      ondone()
    } catch (e) {
      error = errText(e)
      await load() // заявку могли уже решить или отменить: карточка показывает, что с ней сейчас
    }
    ask = ''
    busy = false
  }

  function copy(text: string) {
    void navigator.clipboard?.writeText(text).then(() => (note = 'Реквизиты скопированы'))
  }

  $effect(() => {
    void load()
  })
</script>

<div class="top">
  <span class="sp"></span>
  <a class="btn quiet icon" href={place('withdrawals')} title="Закрыть" aria-label="Закрыть"><Icon name="x" /></a>
</div>

{#if view}
  <header class="head">
    <h1>Заявка №{view.id} на <span class="num">{view.amount}</span></h1>
    <div class="sub"><a href={place('users', String(view.userId))}>{view.name}</a><span>создана {view.created}</span></div>
    <div class="plates"><Badge tone={view.tone}>{view.status}</Badge></div>
  </header>
{/if}

{#if error}<div class="msg"><Note tone="danger">{error}</Note></div>{/if}
{#if note}<p class="msg ok" role="status">{note}</p>{/if}

{#if view}
  <div class="body">
    <section aria-labelledby="w-details">
      <h2 id="w-details">Куда перевести</h2>
      <div class="details">
        <p>{view.details}</p>
        <button type="button" class="btn quiet icon" title="Скопировать реквизиты" aria-label="Скопировать реквизиты" onclick={() => copy(view.details)}
          ><Icon name="copy" /></button
        >
      </div>
      <p class="muted small">Личные данные абонента: только для этой выплаты, в журнал не попадают.</p>
    </section>

    <section aria-labelledby="w-money">
      <h2 id="w-money">Деньги за друзей</h2>
      <dl class="kv">
        {#each view.money as m (m.label)}<dt>{m.label}</dt><dd class="num">{m.value}</dd>{/each}
      </dl>
    </section>

    {#if !view.open}
      <section aria-labelledby="w-done">
        <h2 id="w-done">Решение</h2>
        <dl class="kv">
          <dt>Когда</dt>
          <dd>{view.decided || 'нет'}</dd>
          {#if view.by}<dt>Кто решил</dt><dd class="mono">{view.by}</dd>{/if}
          {#if view.reason}<dt>Причина</dt><dd>{view.reason}</dd>{/if}
        </dl>
      </section>
    {:else}
      <div class="acts">
        {#if view.taken}
          <button type="button" class="primary" disabled={busy} onclick={() => (ask = 'paid')}>Выплачено</button>
        {:else}
          <button type="button" class="primary" disabled={busy} onclick={take}>Взять в выплату</button>
        {/if}
        <button type="button" disabled={busy} onclick={() => (ask = 'reject')}>Отказать</button>
      </div>
      {#if view.taken}
        <p class="muted small">В выплате с {view.takenAt}, абонент её не отменит. Переведите деньги сами, потом отметьте «Выплачено». При отказе сумма вернётся абоненту на баланс.</p>
      {:else}
        <p class="muted small">Перед переводом возьмите заявку в выплату: после этого абонент её не отменит. При отказе сумма вернётся абоненту на баланс.</p>
      {/if}
    {/if}
  </div>
{/if}

{#if ask === 'paid' && view}
  <Dialog title="Отметить выплату?" description="Отметьте, только если уже перевели {view.amount}. Отменить отметку нельзя, абонент получит уведомление." onclose={() => (ask = '')}>
    {#snippet actions()}
      <button type="button" onclick={() => (ask = '')}>Не сейчас</button>
      <button type="button" class="primary" disabled={busy} onclick={decide}>Выплачено</button>
    {/snippet}
  </Dialog>
{:else if ask === 'reject' && view}
  <Dialog title="Отказать в выводе?" description="Сумма {view.amount} вернётся абоненту на баланс, причину он увидит в уведомлении." onclose={() => (ask = '')}>
    <Field label="Причина" id="w-reason" hint={reason && why ? why : `До ${MAX_REASON} знаков`}
      ><textarea id="w-reason" rows="3" maxlength={MAX_REASON} bind:value={reason}></textarea></Field
    >
    {#snippet actions()}
      <button type="button" onclick={() => (ask = '')}>Не сейчас</button>
      <button type="button" class="danger" disabled={busy || !!why} onclick={decide}>Отказать</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .top {
    position: sticky;
    top: 0;
    z-index: 2;
    display: flex;
    align-items: center;
    min-height: 52px;
    padding: 0 12px 0 16px;
    border-bottom: 1px solid var(--rule-2);
    background: var(--pop);
  }
  .sp {
    flex: 1;
  }
  .head {
    padding: 20px 24px 0;
  }
  h1 {
    font-size: 20px;
    line-height: 1.3;
  }
  .sub {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 12px;
    margin-top: 2px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .plates {
    margin-top: 12px;
  }
  .msg {
    margin: 12px 24px 0;
  }
  .body {
    padding: 20px 24px 32px;
  }
  section + section,
  section + .acts {
    margin-top: 28px;
  }
  h2 {
    margin: 0 0 8px;
  }
  .details {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 12px 14px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
  }
  .details p {
    flex: 1;
    min-width: 0;
    margin: 0;
    overflow-wrap: anywhere;
    white-space: pre-line;
  }
  .small {
    margin: 8px 0 0;
    font-size: 12px;
  }
  .acts {
    display: flex;
    gap: 8px;
  }
  @media (max-width: 760px) {
    .msg {
      margin-inline: 16px;
    }
    .head,
    .body {
      padding-inline: 16px;
    }
  }
</style>
