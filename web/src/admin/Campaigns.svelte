<script lang="ts">
  import type { AdminCampaign, AdminCampaignList, AdminCampaignReport } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { campaignView, emptyCampaign, formToCampaign, reportView } from './campaignsView'
  import { range } from './overviewView'

  let rows = $state<ReturnType<typeof campaignView>[]>([])
  let error = $state('')
  let note = $state('')
  let form = $state(emptyCampaign())
  let from = $state(range(7).from)
  let to = $state(range(7).to)
  let openId = $state(0)
  let report = $state<ReturnType<typeof reportView> | null>(null)

  async function load() {
    try {
      rows = (await api<AdminCampaignList>('GET', '/campaigns')).items.map(campaignView)
    } catch (e) {
      error = errText(e)
    }
  }

  async function create(e: Event) {
    e.preventDefault()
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
      form = emptyCampaign()
      await load()
    } catch (err) {
      error = errText(err)
    }
  }

  async function toggle(r: ReturnType<typeof campaignView>) {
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
      report = reportView(await api<AdminCampaignReport>('GET', `/campaigns/${id}/report` + qs({ from, to })))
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

<h1>Кампании</h1>
{#if error}<p class="err">{error}</p>{/if}
{#if note}<p class="ok">{note}</p>{/if}
<section class="box">
  <form class="row" onsubmit={create}>
    <input placeholder="Код, латиница и цифры" aria-label="Код" bind:value={form.code} />
    <input placeholder="Название" aria-label="Название" bind:value={form.name} />
    <label for="cp">доля партнёра, %</label><input id="cp" size="3" bind:value={form.percent} />
    <button class="primary">Создать</button>
  </form>
</section>
<div class="row">
  <label for="cf">с</label><input id="cf" type="date" bind:value={from} />
  <label for="ct">по</label><input id="ct" type="date" bind:value={to} />
  <span class="muted">период отчёта</span>
</div>
<table class="tbl">
  <thead><tr><th>Код</th><th>Название</th><th>Доля</th><th>Создана</th><th>Ссылка</th><th></th></tr></thead>
  <tbody>
    {#each rows as r (r.id)}
      <tr>
        <td data-label="Код">{r.code}{r.active ? '' : ' (выключена)'}</td>
        <td data-label="Название">{r.name}</td>
        <td data-label="Доля">{r.percent}</td>
        <td data-label="Создана">{r.created}</td>
        <td data-label="Ссылка">
          {#if r.link}<button onclick={() => copy(r.link)}>Скопировать</button>{:else}<span class="muted">нет имени бота</span>{/if}
        </td>
        <td>
          <button onclick={() => show(r.id)}>Отчёт</button>
          <button onclick={() => toggle(r)}>{r.active ? 'Выключить' : 'Включить'}</button>
        </td>
      </tr>
    {/each}
  </tbody>
</table>
{#if report && openId}
  <h2>{report.title}</h2>
  <div class="row">
    {#each report.tiles as t (t.title)}
      <section class="box"><div class="muted">{t.title}</div><strong>{t.value}</strong></section>
    {/each}
  </div>
  <p class="muted">Доля партнёра это расчётная цифра: выручка за вычетом возвратов на процент кампании. Выплаты делаются вручную.</p>
{/if}
