<script lang="ts">
  import Pill from './ui/Pill.svelte'
  import type { AdminCampaign, AdminCampaignList, AdminCampaignReport } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { campaignView, emptyCampaign, formToCampaign, reportView } from './campaignsView'
  import { can } from './menu'
  import { session } from './session.svelte'
  import Field from './ui/Field.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Stats from './ui/Stats.svelte'
  import Table from './ui/Table.svelte'

  type Row = ReturnType<typeof campaignView>

  let rows = $state<Row[]>([])
  let error = $state('')
  let note = $state('')
  let form = $state<ReturnType<typeof emptyCampaign> | null>(null)
  // Пустые даты: период отчёта по умолчанию считает сервер (7 дней по его сегодняшний день), ответ заполняет поля.
  let from = $state('')
  let to = $state('')
  let openId = $state(0)
  let report = $state<ReturnType<typeof reportView> | null>(null)

  const edit = $derived(session.me ? can(session.me, 'promo') : false) // создавать и выключать кампании

  async function load() {
    try {
      rows = (await api<AdminCampaignList>('GET', '/campaigns')).items.map(campaignView)
    } catch (e) {
      error = errText(e)
    }
  }

  async function create(e: Event) {
    e.preventDefault()
    if (!form) return
    error = ''
    note = ''
    const body = formToCampaign(form)
    if ('error' in body) {
      error = body.error
      return
    }
    try {
      await api<AdminCampaign>('POST', '/campaigns', body.ok)
      note = 'Кампания создана'
      form = null
      await load()
    } catch (err) {
      error = errText(err)
    }
  }

  async function toggle(r: Row) {
    error = ''
    try {
      await api<AdminCampaign>('POST', `/campaigns/${r.id}`, { name: r.name, partner_percent: parseInt(r.percent, 10), active: !r.active })
      await load()
    } catch (e) {
      error = errText(e)
    }
  }

  async function show(id: number) {
    error = ''
    openId = id
    try {
      const res = await api<AdminCampaignReport>('GET', `/campaigns/${id}/report` + qs({ from, to }))
      from = res.from
      to = res.to
      report = reportView(res)
    } catch (e) {
      report = null
      error = errText(e)
    }
  }

  async function copy(link: string) {
    try {
      await navigator.clipboard.writeText(link)
      note = 'Ссылка скопирована'
    } catch {
      error = 'Браузер не дал скопировать: выделите ссылку вручную'
    }
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Кампании" note="Ссылки для рекламы и партнёров: запуски, оплаты и доля партнёра.">
  {#snippet action()}
    {#if edit && !form}<button class="primary" onclick={() => (form = emptyCampaign())}>Новая кампания</button>{/if}
  {/snippet}
</ScreenHead>

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#if form}
  <section class="box">
    <h2>Новая кампания</h2>
    <form class="form2" onsubmit={create}>
      <Field label="Код" id="cc" hint="Латиница и цифры, попадёт в ссылку"><input id="cc" autocomplete="off" bind:value={form.code} /></Field>
      <Field label="Название" id="cn"><input id="cn" bind:value={form.name} /></Field>
      <Field label="Доля партнёра, %" id="cp" hint="От выручки за вычетом возвратов"><input id="cp" inputmode="numeric" bind:value={form.percent} /></Field>
      <div class="field wide row">
        <button class="primary">Создать</button>
        <button type="button" class="quiet" onclick={() => (form = null)}>Отмена</button>
      </div>
    </form>
  </section>
{/if}

{#snippet code(r: Row)}<span>{r.code}</span>{#if !r.active}<Pill>выключена</Pill>{/if}{/snippet}
{#snippet link(r: Row)}
  {#if r.link}<button class="quiet" onclick={() => copy(r.link)}>Скопировать</button>{:else}<span class="muted">нет имени бота</span>{/if}
{/snippet}
{#snippet acts(r: Row)}
  <div class="row">
    <button onclick={() => show(r.id)}>Отчёт</button>
    {#if edit}<button class="quiet" onclick={() => toggle(r)}>{r.active ? 'Выключить' : 'Включить'}</button>{/if}
  </div>
{/snippet}

{#snippet firstCampaign()}<button class="primary" onclick={() => (form = emptyCampaign())}>Создать кампанию</button>{/snippet}
<Table
  {rows}
  key={(r) => r.id}
  empty="Кампаний пока нет: ссылка кампании считает запуски и оплаты от рекламы или партнёра"
  emptyAction={edit && !form ? firstCampaign : undefined}
  cols={[
    { label: 'Код', cell: code },
    { label: 'Название', text: (r) => r.name },
    { label: 'Доля', num: true, text: (r) => r.percent },
    { label: 'Создана', text: (r) => r.created },
    { label: 'Ссылка', cell: link },
    { label: 'Действия', cell: acts },
  ]}
/>

{#if openId}
  <section class="report">
    <h2>{report?.title ?? 'Отчёт'}</h2>
    <form
      class="row"
      onsubmit={(e) => {
        e.preventDefault()
        void show(openId)
      }}
    >
      <label for="cf">с</label><input id="cf" type="date" bind:value={from} />
      <label for="ct">по</label><input id="ct" type="date" bind:value={to} />
      <button class="quiet">Показать</button>
    </form>
    {#if report}<Stats items={report.stats} />{/if}
    <Note>Доля партнёра расчётная: выручка за вычетом возвратов на процент кампании. Выплаты делаются вручную.</Note>
  </section>
{/if}

<style>
  .report {
    margin-top: 24px;
  }
</style>
