<script module lang="ts">
  // Новый ключ виден, пока владелец не нажмёт «Готово»: после «Да» каркас монтирует экран заново,
  // а сервер второй раз ключ не покажет.
  const shown = $state({ token: '', name: '' })

  /** Забыть показанный ключ: «Готово» и тесты. */
  export function forgetShownKey() {
    shown.token = ''
    shown.name = ''
  }
</script>

<script lang="ts">
  import type { AdminReadKeyList, AdminReadKeyNew } from '../lib/types.gen'
  import { api, errText } from './api'
  import { keyView } from './teamView'
  import { trackPending } from './ui/confirms.svelte'
  import Field from './ui/Field.svelte'
  import Note from './ui/Note.svelte'
  import Pill from './ui/Pill.svelte'
  import Table from './ui/Table.svelte'

  // Ключи для своих сервисов владельца: сервис со своего адреса читает сводку, абонентов и платежи
  // по заголовку Authorization. Новый ключ работает после «Да» в боте, отключается сразу.
  type Key = ReturnType<typeof keyView>

  let keys = $state<Key[]>([])
  let error = $state('')
  let note = $state('')
  let adding = $state(false)
  let name = $state('')
  let ip = $state('')

  async function load() {
    try {
      keys = (await api<AdminReadKeyList>('GET', '/keys')).items.map(keyView)
    } catch (e) {
      error = errText(e)
    }
  }

  async function create(e: Event) {
    e.preventDefault()
    error = ''
    note = ''
    try {
      const res = await api<AdminReadKeyNew>('POST', '/keys', { name, ip })
      trackPending(res)
      shown.token = res.token
      shown.name = name.trim()
      name = ''
      ip = ''
      adding = false
    } catch (err) {
      error = errText(err)
    }
  }

  async function copy() {
    error = ''
    try {
      await navigator.clipboard.writeText(shown.token)
      note = 'Ключ скопирован'
    } catch {
      error = 'Браузер не дал скопировать: выделите ключ вручную'
    }
  }

  async function off(id: number) {
    error = ''
    note = ''
    try {
      await api('POST', `/keys/${id}/off`)
      note = 'Ключ отключён'
      await load()
    } catch (e) {
      error = errText(e)
    }
  }

  $effect(() => {
    void load()
  })
</script>

<section class="keys" aria-labelledby="keys-h">
  <div class="sec-h">
    <h2 id="keys-h">Ключи для своих сервисов</h2>
    <span class="c">только чтение: сводка, абоненты, платежи</span>
    {#if !adding}<button class="add" onclick={() => (adding = true)}>Новый ключ</button>{/if}
  </div>

  {#if error}<Note tone="danger">{error}</Note>{/if}
  {#if note}<p class="ok" role="status">{note}</p>{/if}

  {#if shown.token}
    <section class="box key-once">
      <h3>Ключ «{shown.name}»</h3>
      <p class="muted">Скопируйте его сейчас: второй раз ключ не покажем. Заработает после «Да» в боте и только с адреса сервера.</p>
      <code class="mono">{shown.token}</code>
      <div class="row">
        <button class="primary" onclick={copy}>Скопировать</button>
        <button class="quiet" onclick={forgetShownKey}>Готово</button>
      </div>
    </section>
  {/if}

  {#if adding}
    <section class="box">
      <form class="form2" onsubmit={create}>
        <Field label="Название" id="rkname" hint="Кто ходит с этим ключом, до 40 знаков">
          <input id="rkname" autocomplete="off" maxlength="40" bind:value={name} />
        </Field>
        <Field label="IP сервера" id="rkip" hint="Один адрес IPv4 или IPv6, с другого ключ не пустят">
          <input id="rkip" autocomplete="off" spellcheck="false" bind:value={ip} />
        </Field>
        <div class="field wide row">
          <button class="primary">Создать ключ</button>
          <button type="button" class="quiet" onclick={() => (adding = false)}>Отмена</button>
        </div>
      </form>
    </section>
  {/if}

  {#snippet keyState(k: Key)}{#if k.canOff}<span>{k.state}</span>{:else}<Pill>{k.state}</Pill>{/if}{/snippet}
  {#snippet offBtn(k: Key)}
    {#if k.canOff}<button class="quiet" onclick={() => off(k.id)}>Отключить</button>{/if}
  {/snippet}

  <Table
    rows={keys}
    key={(k) => k.id}
    empty="Ключей пока нет"
    cols={[
      { label: 'Название', text: (k) => k.name },
      { label: 'IP сервера', nowrap: true, text: (k) => k.ip },
      { label: 'Создан', nowrap: true, text: (k) => k.created },
      { label: 'Последний запрос', nowrap: true, text: (k) => k.seen },
      { label: 'Состояние', cell: keyState },
      { label: 'Действия', act: true, cell: offBtn },
    ]}
  />
</section>

<style>
  .keys {
    margin-top: 24px;
  }
  .add {
    margin-left: auto;
  }
  /* На телефоне заголовок и кнопка в одну строку, пояснение под ними. */
  @media (max-width: 640px) {
    .sec-h {
      flex-wrap: wrap;
    }
    h2 {
      flex: 1;
    }
    .c {
      order: 1;
      width: 100%;
    }
  }
  .key-once code {
    display: block;
    margin: 8px 0;
    padding: 10px 12px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-s);
    overflow-wrap: anywhere;
    user-select: all;
  }
</style>
