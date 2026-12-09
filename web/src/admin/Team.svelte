<script lang="ts">
  import Pill from './ui/Pill.svelte'
  import type { AdminSessionList, AdminSettingResult, AdminTeam } from '../lib/types.gen'
  import { api, errText } from './api'
  import ReadKeys from './ReadKeys.svelte'
  import { memberView, permTitles, sessionView } from './teamView'
  import { trackPending } from './ui/confirms.svelte'
  import Field from './ui/Field.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Table from './ui/Table.svelte'
  import Toggle from './ui/Toggle.svelte'

  type Member = ReturnType<typeof memberView>
  type Sess = ReturnType<typeof sessionView>

  let members = $state<Member[]>([])
  let sessions = $state<Sess[]>([])
  let error = $state('')
  let note = $state('')
  let adding = $state(false)
  let tg = $state('')
  let password = $state('')
  let chosen = $state<string[]>([])

  async function load() {
    try {
      members = (await api<AdminTeam>('GET', '/team')).items.map(memberView)
      sessions = (await api<AdminSessionList>('GET', '/sessions')).items.map(sessionView)
    } catch (e) {
      error = errText(e)
    }
  }

  async function add(e: Event) {
    e.preventDefault()
    error = ''
    note = ''
    const id = Number(tg)
    if (!Number.isSafeInteger(id) || id <= 0) {
      error = 'Telegram ID: целое число'
      return
    }
    try {
      const res = await api<AdminSettingResult>('POST', '/team/add', { tg_id: id, password, perms: chosen })
      note = trackPending(res) ? 'Помощник появится после «Да» в боте' : 'Помощник добавлен'
      password = ''
      adding = false
      await load()
    } catch (err) {
      error = errText(err)
    }
  }

  async function remove(id: number) {
    error = ''
    note = ''
    try {
      const res = await api<AdminSettingResult>('POST', '/team/remove', { tg_id: id })
      note = trackPending(res) ? 'Помощник будет отключён после «Да» в боте' : 'Помощник отключён'
      await load()
    } catch (e) {
      error = errText(e)
    }
  }

  async function closeSession(id: string) {
    error = ''
    try {
      await api('POST', '/sessions/close', { id })
      await load()
    } catch (e) {
      error = errText(e)
    }
  }

  function perm(id: string, on: boolean) {
    chosen = on ? [...chosen, id] : chosen.filter((p) => p !== id)
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Команда" note="Помощники, их права, открытые сессии и ключи своих сервисов. Добавить и убрать помощника можно после «Да» в боте.">
  {#snippet action()}
    {#if !adding}<button class="primary" onclick={() => (adding = true)}>Добавить помощника</button>{/if}
  {/snippet}
</ScreenHead>

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#if adding}
  <section class="box">
    <h2>Новый помощник</h2>
    <form class="form2" onsubmit={add}>
      <Field label="Telegram ID" id="htg"><input id="htg" inputmode="numeric" autocomplete="off" bind:value={tg} /></Field>
      <Field label="Пароль" id="hpw" hint="От 10 знаков, пароль владельца здесь не меняется">
        <input id="hpw" type="password" autocomplete="new-password" bind:value={password} />
      </Field>
      <fieldset class="field wide perms">
        <legend>Права</legend>
        {#each Object.entries(permTitles) as [id, title] (id)}
          <Toggle checked={chosen.includes(id)} label={title} onchange={(on) => perm(id, on)} />
        {/each}
      </fieldset>
      <div class="field wide row">
        <button class="primary">Добавить</button>
        <button type="button" class="quiet" onclick={() => (adding = false)}>Отмена</button>
      </div>
    </form>
  </section>
{/if}

{#snippet removeBtn(m: Member)}
  {#if m.canRemove}<button class="quiet" onclick={() => remove(m.tg)}>Убрать</button>{/if}
{/snippet}
{#snippet who(s: Sess)}<span>{s.admin}</span>{#if s.current}<Pill tone="info">вы</Pill>{/if}{/snippet}
{#snippet closeBtn(s: Sess)}<button class="quiet" onclick={() => closeSession(s.id)}>Закрыть</button>{/snippet}

<Table
  rows={members}
  key={(m) => m.tg}
  cols={[
    { label: 'Telegram ID', text: (m) => String(m.tg) },
    { label: 'Роль', text: (m) => m.role },
    { label: 'Права', text: (m) => m.perms },
    { label: 'Действия', act: true, cell: removeBtn },
  ]}
/>

<h2>Открытые сессии</h2>
<Table
  rows={sessions}
  key={(s) => s.id}
  empty="Открытых сессий нет"
  cols={[
    { label: 'Админ', cell: who },
    { label: 'IP', text: (s) => s.ip },
    { label: 'Браузер', text: (s) => s.agent },
    { label: 'Последний запрос', nowrap: true, text: (s) => s.seen },
    { label: 'Действия', act: true, cell: closeBtn },
  ]}
/>

<ReadKeys />

<style>
  .perms {
    margin: 0;
    padding: 0;
    border: 0;
  }
  .perms legend {
    margin-bottom: 4px;
    font-weight: 600;
  }
</style>
