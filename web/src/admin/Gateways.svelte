<script lang="ts">
  import { tick } from 'svelte'
  import type { AdminGatewayList, AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { gatewayView } from './configView'
  import SettingField from './SettingField.svelte'
  import { trackPending } from './ui/confirms.svelte'
  import Icon from './ui/Icon.svelte'
  import Badge from './ui/Badge.svelte'
  import Note from './ui/Note.svelte'
  import { appliesNote } from './ui/saved'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Switch from './ui/Switch.svelte'

  // Деньги / Кассы: группами по состоянию: включены, выключены с ключами, без ключей. Состояние говорит группа,
  // у строки название, последняя оплата и выключатель, настройки кассы раскрываются под строкой формой. Адрес #/money/gateways/<касса> (сигнал «касса без ключей») сразу раскрывает
  // её. Ждущие ответа кассы здесь не считаются: их место группа на «Платежах».
  let { arg = '' }: { arg?: string } = $props()

  type Row = ReturnType<typeof gatewayView>

  let rows = $state<Row[]>([])
  let raw = $state<AdminGatewayList['items']>([])
  let open = $state<string[]>([])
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

  const groups = $derived(
    [
      { title: 'Включены', rows: rows.filter((g) => g.enabled) },
      { title: 'Выключены', rows: rows.filter((g) => !g.enabled && g.canEnable) },
      { title: 'Ключи не заполнены', rows: rows.filter((g) => !g.enabled && !g.canEnable) },
    ].filter((g) => g.rows.length),
  )

  const flip = (name: string) => (open = open.includes(name) ? open.filter((x) => x !== name) : [...open, name])

  $effect(() => {
    void load()
  })

  // Касса из адреса раскрыта и видна, когда список пришёл.
  $effect(() => {
    if (!arg || !rows.some((g) => g.name === arg)) return
    if (!open.includes(arg)) open = [...open, arg]
    void tick().then(() => document.getElementById('gw-' + arg)?.scrollIntoView?.({ block: 'start' }))
  })
</script>

<ScreenHead title="Кассы" note="Способы оплаты: включение, ключи, порядок и пределы сумм. Ключи хранятся зашифрованными." />

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#each groups as grp (grp.title)}
  <section class="group" aria-label={grp.title}>
    <h2>{grp.title}<span>{grp.rows.length}</span></h2>
    {#each grp.rows as g (g.name)}
      <div class="gw" id={'gw-' + g.name} class:open={open.includes(g.name)}>
        <div class="head">
          <div class="grow">
            <b>{g.title}</b>
            {#if g.enabled || g.paid}<small>{g.paid ? `последняя оплата ${g.lastPaid}` : g.lastPaid}</small>{/if}
          </div>
          {#if g.enabled && !g.canEnable}<Badge tone="warn">{g.state}</Badge>{/if}
          {#if g.enabled || g.canEnable}
            <Switch checked={g.enabled} label="{g.title}: {g.enabled ? 'выключить' : 'включить'}" onchange={(on) => toggle(g.name, on)} />
          {/if}
          <button type="button" class="btn sm" aria-expanded={open.includes(g.name)} onclick={() => flip(g.name)}
            >Настроить<Icon name={open.includes(g.name) ? 'chevu' : 'chevd'} size={14} /></button
          >
        </div>
        {#if open.includes(g.name)}
          <div class="body">
            {#each g.settings as s (s.key)}<SettingField {s} onsaved={load} />{/each}
          </div>
        {/if}
      </div>
    {/each}
  </section>
{:else}
  <p class="muted">Касс нет.</p>
{/each}

<style>
  .group {
    max-width: 960px;
    margin-bottom: 32px;
  }
  .group h2 {
    display: flex;
    gap: 8px;
    margin: 0;
    padding-bottom: 10px;
  }
  .group h2 span {
    color: var(--ink-3);
    font-weight: 400;
  }
  .gw {
    border-top: 1px solid var(--rule-2);
  }
  .gw:last-child {
    border-bottom: 1px solid var(--rule-2);
  }
  .head {
    display: flex;
    align-items: center;
    gap: 16px;
    min-height: 52px;
    padding: 8px 0;
  }
  .grow {
    display: grid;
    flex: 1;
    min-width: 0;
  }
  .grow b {
    font-size: 14px;
    font-weight: 500;
  }
  .grow small {
    color: var(--ink-3);
    font-size: 12px;
  }
  .body {
    padding: 4px 0 16px;
  }
  @media (max-width: 640px) {
    .head {
      flex-wrap: wrap;
      gap: 8px 12px;
    }
    .grow {
      flex: 1 1 140px;
    }
  }
</style>
