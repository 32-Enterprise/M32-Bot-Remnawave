<script lang="ts">
  import type { AdminBroadcast, AdminBroadcastList, AdminSegmentCount, AdminSettingResult } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { bcView, segments } from './broadcastView'
  import { trackPending } from './ui/confirms.svelte'
  import Field from './ui/Field.svelte'
  import Note from './ui/Note.svelte'
  import Pill from './ui/Pill.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Table from './ui/Table.svelte'

  type Row = ReturnType<typeof bcView>

  let segment = $state('all')
  let count = $state<number | null>(null)
  let text = $state('')
  let buttonText = $state('')
  let buttonUrl = $state('')
  let rows = $state<Row[]>([])
  let error = $state('')
  let note = $state('')

  async function load() {
    try {
      const res = await api<AdminBroadcastList>('GET', '/broadcasts')
      rows = res.items.map(bcView)
    } catch (e) {
      error = errText(e)
    }
  }

  async function loadCount() {
    count = null
    try {
      count = (await api<AdminSegmentCount>('GET', '/broadcasts/segment' + qs({ segment }))).count
    } catch (e) {
      error = errText(e)
    }
  }

  async function create(e: Event) {
    e.preventDefault()
    error = ''
    note = ''
    try {
      await api<AdminBroadcast>('POST', '/broadcasts', { segment, text, button_text: buttonText, button_url: buttonUrl })
      note = 'Черновик сохранён: проверьте его на себе и запустите'
      text = ''
      await load()
    } catch (err) {
      error = errText(err)
    }
  }

  async function act(id: number, what: 'test' | 'start' | 'cancel', done: string) {
    error = ''
    note = ''
    try {
      const res = await api<AdminSettingResult>('POST', `/broadcasts/${id}/${what}`)
      // Запуск ждёт «Да» в боте: срок на плашке в шапке.
      note = trackPending(res) ? 'Рассылка пойдёт после «Да» в боте' : done
    } catch (e) {
      error = errText(e)
    }
    await load()
  }

  $effect(() => {
    void load()
    // Пока рассылка идёт, прогресс обновляется раз в 2 секунды. Таймер снимается вместе с экраном.
    const timer = setInterval(() => {
      if (rows.some((r) => r.running)) void load()
    }, 2000)
    return () => clearInterval(timer)
  })
  $effect(() => {
    void segment
    void loadCount()
  })
</script>

<ScreenHead title="Рассылки" note="Сообщение абонентам: черновик, проверка на себе, запуск после «Да» в боте." />

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

<div class="split">
  <section class="box">
    <h2>Новая рассылка</h2>
    <form class="form2" onsubmit={create}>
      <Field label="Кому" id="seg" hint={count === null ? 'Считаем получателей…' : `Получателей: ${count}`} wide>
        <select id="seg" bind:value={segment}>{#each segments as s (s.id)}<option value={s.id}>{s.title}</option>{/each}</select>
      </Field>
      <Field label="Текст" id="txt" hint="До 4096 знаков" wide><textarea id="txt" rows="8" maxlength="4096" bind:value={text}></textarea></Field>
      <Field label="Подпись кнопки" id="bt" hint="Необязательно"><input id="bt" maxlength="64" bind:value={buttonText} /></Field>
      <Field label="Ссылка кнопки" id="bu"><input id="bu" placeholder="https://…" bind:value={buttonUrl} /></Field>
      <div class="field wide row"><button class="primary" disabled={!text.trim()}>Сохранить черновик</button></div>
    </form>
  </section>
  <aside>
    <Note>
      Разметка Telegram: b, i, u, s, a, code, pre, blockquote. Черновик сначала отправьте себе, потом запустите: рассылка
      пойдёт после «Да» в боте.
    </Note>
  </aside>
</div>

{#snippet progress(r: Row)}
  <div class="prog">
    <progress max="100" value={r.progress}></progress><span class="num">{r.progress}%</span>
  </div>
  <small class="muted">{r.counts}</small>
{/snippet}
{#snippet firstBroadcast()}<button onclick={() => document.getElementById('txt')?.focus()}>Написать рассылку</button>{/snippet}
{#snippet status(r: Row)}<Pill tone={r.tone}>{r.status}</Pill>{/snippet}
{#snippet acts(r: Row)}
  <div class="row">
    {#if r.canTest}<button onclick={() => act(r.id, 'test', 'Отправлено вам в Telegram')}>Отправить себе</button>{/if}
    {#if r.canStart}<button class="primary" onclick={() => act(r.id, 'start', 'Рассылка запущена')}>Запустить</button>{/if}
    {#if r.canCancel}<button class="danger" onclick={() => act(r.id, 'cancel', 'Рассылка отменена')}>Отменить</button>{/if}
  </div>
{/snippet}

<h2>Все рассылки</h2>
<Table
  {rows}
  key={(r) => r.id}
  empty="Рассылок пока нет: напишите текст выше и сохраните черновик"
  emptyAction={firstBroadcast}
  cols={[
    { label: 'Создана', nowrap: true, text: (r) => r.created },
    { label: 'Кому', text: (r) => r.segment },
    { label: 'Текст', wrap: true, text: (r) => r.text },
    { label: 'Статус', nowrap: true, cell: status },
    { label: 'Прогресс', cell: progress },
    { label: 'Действия', cell: acts },
  ]}
/>

<style>
  .prog {
    display: flex;
    align-items: center;
    gap: 8px;
  }
</style>
