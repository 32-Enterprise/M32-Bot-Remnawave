<script lang="ts">
  import Pill from './ui/Pill.svelte'
  import type { AdminCampaign, AdminCampaignList, AdminCampaignReport, AdminRefLeaders } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { campaignView, emptyCampaign, formToCampaign, refLeaderView, reportView } from './campaignsView'
  import { can } from './menu'
  import { session } from './session.svelte'
  import Field from './ui/Field.svelte'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Sheet from './ui/Sheet.svelte'
  import Figures from './ui/Figures.svelte'
  import Table from './ui/Table.svelte'

  type Row = ReturnType<typeof campaignView>
  type Leader = ReturnType<typeof refLeaderView>

  let rows = $state<Row[]>([])
  let leaders = $state<Leader[]>([])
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

  // Кто сколько привёл по личным ссылкам: список считает сервер, до 100 строк по числу пришедших.
  async function loadLeaders() {
    try {
      leaders = (await api<AdminRefLeaders>('GET', '/referrals')).items.map(refLeaderView)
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

  function closeReport() {
    openId = 0
    report = null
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
    void loadLeaders()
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
  {#if r.link}
    <span class="lnk"
      ><code>{r.link.replace(/^https:\/\//, '')}</code><button
        type="button"
        class="btn quiet icon sm"
        title="Скопировать ссылку"
        aria-label="Скопировать ссылку {r.code}"
        onclick={() => copy(r.link)}><Icon name="copy" size={14} /></button
      ></span
    >
  {:else}<span class="muted">нет имени бота</span>{/if}
{/snippet}
{#snippet acts(r: Row)}
  <div class="row">
    <button class="btn sm" onclick={() => show(r.id)}>Отчёт</button>
    {#if edit}<button class="quiet onoff" onclick={() => toggle(r)}>{r.active ? 'Выключить' : 'Включить'}</button>{/if}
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
    { label: 'Действия', act: true, cell: acts },
  ]}
/>

{#snippet who(r: Leader)}<a class="who" href={r.href}><span class="av" aria-hidden="true">{r.initial.letter}</span>{r.name}</a>{/snippet}
<section class="refs" aria-labelledby="refs-h">
  <div class="sec-h">
    <h2 id="refs-h">Кто сколько привёл</h2>
    <span class="c">по личным ссылкам абонентов, первые 100</span>
  </div>
  <Table
    rows={leaders}
    key={(r) => r.id}
    empty="По личным ссылкам пока никто не пришёл"
    cols={[
      { label: 'Абонент', cell: who },
      { label: 'Пришло', num: true, text: (r) => r.invited },
      { label: 'Купили', num: true, text: (r) => r.bought },
      { label: 'Начислено', num: true, nowrap: true, text: (r) => r.earned },
      { label: 'Дней', num: true, text: (r) => r.days },
    ]}
  />
</section>

{#if openId}
  <!-- Отчёт кампании панелью справа, без затемнения: список слева живой, «Отчёт» другой строки меняет панель. -->
  <Sheet label="Отчёт кампании" modal={false} onclose={closeReport}>
    <div class="bar">
      <h2>{report?.title ?? 'Отчёт'}</h2>
      <button type="button" class="btn quiet icon" title="Закрыть" aria-label="Закрыть" onclick={closeReport}><Icon name="x" /></button>
    </div>
    <div class="rep">
      <form
        class="per"
        onsubmit={(e) => {
          e.preventDefault()
          void show(openId)
        }}
      >
        <label for="cf">с</label><input id="cf" type="date" bind:value={from} />
        <label for="ct">по</label><input id="ct" type="date" bind:value={to} />
        <button class="btn sm">Показать</button>
      </form>
      {#if report}<Figures items={report.stats} />{/if}
      <p class="muted">Доля партнёра расчётная: выручка за вычетом возвратов на процент кампании. Выплаты делаются вручную.</p>
    </div>
  </Sheet>
{/if}

<style>
  .refs {
    margin-top: 32px;
  }
  .refs h2 {
    font-size: 15px;
  }
  .refs .who {
    color: inherit;
    text-decoration: none;
  }
  .lnk {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    min-width: 0;
  }
  .lnk code {
    overflow: hidden;
    color: var(--ink-2);
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .bar {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 56px;
    padding: 0 16px 0 24px;
    border-bottom: 1px solid var(--rule-2);
  }
  .bar h2 {
    flex: 1;
    margin: 0;
    font-size: 15px;
    font-weight: 600;
  }
  .rep {
    padding: 20px 24px;
  }
  .per {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 16px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .rep p {
    margin: 0;
    font-size: 13px;
  }
</style>
