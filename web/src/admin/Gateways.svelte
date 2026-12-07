<script lang="ts">
  import type { AdminGatewayList, AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { gatewayView } from './configView'
  import SettingField from './SettingField.svelte'
  import { trackPending } from './ui/confirms.svelte'
  import Note from './ui/Note.svelte'
  import Pill from './ui/Pill.svelte'
  import { appliesNote } from './ui/saved'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Table from './ui/Table.svelte'
  import Toggle from './ui/Toggle.svelte'

  type Row = ReturnType<typeof gatewayView>

  let rows = $state<Row[]>([])
  let raw = $state<AdminGatewayList['items']>([])
  let error = $state('')
  let note = $state('')

  async function load() {
    try {
      raw = (await api<AdminGatewayList>('GET', '/gateways')).items
      rows = raw.map(gatewayView)
    } catch (e) {
      error = errText(e)
    }
  }

  async function toggle(name: string, on: boolean) {
    error = ''
    note = ''
    const key = `${name}.enabled`
    const restart = raw.find((g) => g.name === name)?.settings.find((s) => s.key === key)?.restart ?? false
    try {
      const res = await api<AdminSettingResult>('POST', '/settings/set', { key, value: String(on) })
      note = trackPending(res) ? '' : appliesNote(restart)
      await load()
    } catch (e) {
      error = errText(e)
      await load()
    }
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Кассы" note="Способы оплаты: включение, ключи, порядок и пределы сумм. Ключи хранятся зашифрованными." />

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#snippet state(g: Row)}<Pill tone={!g.enabled ? 'muted' : g.canEnable ? 'ok' : 'warn'}>{g.state}</Pill>{/snippet}
{#snippet keys(g: Row)}<Pill tone={g.canEnable ? 'ok' : 'danger'}>{g.keys}</Pill>{/snippet}
{#snippet onoff(g: Row)}
  {#if g.enabled || g.canEnable}
    <Toggle checked={g.enabled} label={g.enabled ? 'Включена' : 'Выключена'} onchange={(on) => toggle(g.name, on)} />
  {:else}
    <span class="muted">Сначала заполните ключи</span>
  {/if}
{/snippet}

<Table
  {rows}
  key={(g) => g.name}
  empty="Касс нет"
  cols={[
    { label: 'Касса', text: (g) => g.title },
    { label: 'Состояние', nowrap: true, cell: state },
    { label: 'Ключи', nowrap: true, cell: keys },
    { label: 'Последний оплаченный', nowrap: true, text: (g) => g.lastPaid },
    { label: 'Ждут оплаты', num: true, text: (g) => String(g.pending) },
    { label: 'Включение', cell: onoff },
  ]}
/>

<h2>Настройки касс</h2>
{#each rows as g (g.name)}
  <details class="gw">
    <summary>{g.title}</summary>
    <div class="gw-body">
      {#each g.settings as s (s.key)}<SettingField {s} onsaved={load} />{/each}
    </div>
  </details>
{/each}

<style>
  .gw {
    border: 1px solid var(--line);
    border-radius: var(--radius);
    background: var(--surface);
    margin-bottom: 8px;
  }
  .gw summary {
    padding: 14px 20px;
    cursor: pointer;
    font-weight: 600;
  }
  .gw-body {
    padding: 0 20px 4px;
  }
</style>
