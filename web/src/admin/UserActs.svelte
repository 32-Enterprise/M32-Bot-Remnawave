<script lang="ts" module>
  export type ActMode = '' | 'days' | 'money' | 'msg' | 'ban'
  export type Act = (path: string, body: object, done: string, keyed?: boolean) => Promise<boolean>
</script>

<script lang="ts">
  import Field from './ui/Field.svelte'
  import Money from './ui/Money.svelte'
  import MoreMenu, { type MoreItem } from './ui/MoreMenu.svelte'

  // Действия карточки абонента: главная кнопка «Выдать дни», баланс, сообщение и редкое в «Ещё». Кнопка открывает
  // свою короткую форму под строкой действий. Кнопки по правам: сайт только прячет, каждое действие проверяет сервер.
  let {
    act,
    may,
    banned,
    mode = $bindable(''),
  }: { act: Act; may: { grant: boolean; ban: boolean; support: boolean }; banned: boolean; mode?: ActMode } = $props()

  let days = $state('30')
  let amount = $state<number | null>(null)
  let comment = $state('')
  let text = $state('')
  let why = $state('') // причина бана или разбана
  let error = $state('')

  const toggle = (m: ActMode) => {
    error = ''
    mode = mode === m ? '' : m
  }

  async function run(path: string, body: object, done: string, keyed = false) {
    if (await act(path, body, done, keyed)) mode = ''
  }

  function money(sign: 1 | -1) {
    if (amount === null || amount <= 0) {
      error = 'Сумма: число рублей, например 100 или 50,5'
      return
    }
    error = ''
    void run('balance', { amount: sign * amount, comment }, sign > 0 ? 'Начислено' : 'Списано', true)
  }

  async function send(e: Event) {
    e.preventDefault()
    if (await act('message', { text }, 'Отправлено')) {
      text = ''
      mode = ''
    }
  }

  const more = $derived<MoreItem[]>([
    ...(may.grant
      ? [
          { title: 'Сбросить устройства', run: () => void act('devices/reset', {}, 'Устройства сброшены') },
          { title: 'Перевыпустить ссылку', run: () => void act('link/revoke', {}, 'Ссылка перевыпущена') },
        ]
      : []),
    ...(may.ban ? [{ title: banned ? 'Разбанить' : 'Забанить', danger: !banned, run: () => toggle('ban') }] : []),
  ])
</script>

{#if may.grant || may.support || may.ban}
  <div class="acts-row">
    {#if may.grant}
      <button type="button" class="primary" aria-expanded={mode === 'days'} onclick={() => toggle('days')}>Выдать дни</button>
      <button type="button" aria-expanded={mode === 'money'} onclick={() => toggle('money')}>Баланс</button>
    {/if}
    {#if may.support}<button type="button" aria-expanded={mode === 'msg'} onclick={() => toggle('msg')}>Написать</button>{/if}
    <span class="sp"></span>
    <MoreMenu items={more} />
  </div>
{/if}

{#if mode}
  <div class="act-form">
    {#if mode === 'days'}
      <div class="line">
        <Field label="Дней подписки" id="days"><input id="days" inputmode="numeric" bind:value={days} /></Field>
        <button type="button" class="primary" onclick={() => run('days', { days: Number(days) }, 'Дни выданы', true)}>Выдать</button>
      </div>
    {:else if mode === 'money'}
      <div class="form2">
        <Money bind:kop={amount} label="Сумма" id="amount" />
        <Field label="Комментарий" id="comment" hint="Попадёт в журнал"><input id="comment" bind:value={comment} /></Field>
      </div>
      <div class="row">
        <button type="button" class="primary" onclick={() => money(1)}>Начислить</button>
        <button type="button" onclick={() => money(-1)}>Списать</button>
      </div>
    {:else if mode === 'msg'}
      <form onsubmit={send}>
        <Field label="Сообщение" id="msg" hint="Уйдёт абоненту в Telegram от имени бота"><textarea id="msg" bind:value={text}></textarea></Field>
        <div class="row"><button class="primary" disabled={!text.trim()}>Отправить</button></div>
      </form>
    {:else if mode === 'ban'}
      <div class="danger-zone">
        <div>
          <h2>{banned ? 'Разбанить абонента' : 'Забанить абонента'}</h2>
          <p class="muted">Нужна причина, она попадёт в журнал.</p>
        </div>
        <div class="danger-actions">
          <input aria-label="Причина" placeholder="Причина, попадёт в журнал" bind:value={why} />
          {#if banned}
            <button type="button" disabled={!why.trim()} onclick={() => run('unban', { comment: why }, 'Разбанен')}>Разбанить</button>
          {:else}
            <button type="button" class="danger" disabled={!why.trim()} onclick={() => run('ban', { comment: why }, 'Забанен')}>Забанить</button>
          {/if}
        </div>
      </div>
    {/if}
    {#if error}<p class="err">{error}</p>{/if}
  </div>
{/if}

<style>
  .acts-row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    padding: 16px 24px;
  }
  .sp {
    flex: 1;
  }
  .act-form {
    margin: 0 24px 16px;
    padding: 16px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
  }
  .line {
    display: flex;
    align-items: end;
    gap: 8px;
  }
  .act-form .row {
    margin-bottom: 0;
  }
  .act-form :global(.danger-zone) {
    margin: 0;
    padding: 0;
    border: 0;
  }
  @media (max-width: 760px) {
    .acts-row {
      padding-inline: 16px;
    }
    .act-form {
      margin-inline: 16px;
    }
  }
</style>
