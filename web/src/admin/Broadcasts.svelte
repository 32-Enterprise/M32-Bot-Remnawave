<script lang="ts">
  import type { AdminBroadcast, AdminBroadcastList, AdminSegmentCount, AdminSettingResult } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { bcView, segments } from './broadcastView'
  import { cap } from './format'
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
  // Превью без разметки: теги сняты, текст выводится как есть, без вставки HTML.
  const plain = $derived(text.replace(/<[^>]*>/g, ''))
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
        <select id="seg" bind:value={segment}>{#each segments as s (s.id)}<option value={s.id}>{cap(s.title)}</option>{/each}</select>
      </Field>
      <Field label="Текст" id="txt" hint="До 4096 знаков" wide><textarea id="txt" rows="8" maxlength="4096" bind:value={text}></textarea></Field>
      <Field label="Подпись кнопки" id="bt" hint="Необязательно"><input id="bt" maxlength="64" bind:value={buttonText} /></Field>
      <Field label="Ссылка кнопки" id="bu"><input id="bu" placeholder="https://…" bind:value={buttonUrl} /></Field>
      <div class="field wide row"><button class="primary" disabled={!text.trim()}>Сохранить черновик</button></div>
    </form>
  </section>
  <aside class="pv" aria-label="Как увидит абонент">
    <span class="pv-t">Как увидит абонент</span>
    <div class="chat">
      <div class="bub">
        {#if plain.trim()}{plain}{:else}<span class="muted">Текст рассылки</span>{/if}
      </div>
      {#if buttonText.trim()}<div class="kb">{buttonText}</div>{/if}
    </div>
    <p class="muted">Разметка Telegram: b, i, u, s, a, code, pre, blockquote. Здесь она снята, абонент увидит оформленный текст.</p>
  </aside>
</div>

{#snippet progress(r: Row)}
  {#if !r.draft}
    <div class="prog">
      <progress max="100" value={r.progress}></progress><span class="num">{r.progress}%</span>
    </div>
  {/if}
  <small class="muted">{r.counts}</small>
{/snippet}
{#snippet firstBroadcast()}<button onclick={() => document.getElementById('txt')?.focus()}>Написать рассылку</button>{/snippet}
{#snippet status(r: Row)}<Pill tone={r.tone}>{r.status}</Pill>{/snippet}
{#snippet acts(r: Row)}
  <div class="row">
    {#if r.canTest}<button class="btn sm" onclick={() => act(r.id, 'test', 'Отправлено вам в Telegram')}>Отправить себе</button>{/if}
    {#if r.canStart}<button class="btn sm primary" onclick={() => act(r.id, 'start', 'Рассылка запущена')}>Запустить</button>{/if}
    {#if r.canCancel}<button class="btn sm danger" onclick={() => act(r.id, 'cancel', 'Рассылка отменена')}>Отменить</button>{/if}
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
    { label: 'Прогресс', wrap: true, cell: progress },
    { label: 'Действия', act: true, cell: acts },
  ]}
/>

<style>
  .pv {
    display: grid;
    gap: 10px;
  }
  .pv-t {
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 500;
  }
  .chat {
    display: grid;
    gap: 6px;
    padding: 20px 16px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--n2);
  }
  .bub {
    max-width: 320px;
    min-height: 40px;
    padding: 8px 12px;
    border-radius: 12px 12px 12px 4px;
    background: var(--surface);
    box-shadow: 0 0 0 1px var(--rule-2);
    font-size: 14px;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .kb {
    max-width: 320px;
    padding: 8px 12px;
    border-radius: var(--r-s);
    background: var(--n4);
    font-size: 13px;
    font-weight: 500;
    text-align: center;
  }
  .pv p {
    margin: 0;
    font-size: 12px;
  }
  .prog {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .prog progress {
    flex: 1;
    min-width: 80px;
  }
  .prog .num {
    flex: none;
    white-space: nowrap;
  }
</style>
