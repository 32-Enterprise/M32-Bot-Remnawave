<script lang="ts">
  import { tick } from 'svelte'
  import type { AdminGatewayList, AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { gatewayView } from './configView'
  import SettingField from './SettingField.svelte'
  import { trackPending } from './ui/confirms.svelte'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'
  import Pill from './ui/Pill.svelte'
  import { appliesNote } from './ui/saved'
  import Toggle from './ui/Toggle.svelte'

  // Деньги / Кассы: касса строкой с состоянием, ключами, последней оплатой и выключателем, настройки кассы
  // раскрываются под строкой. Адрес #/money/gateways/<касса> (сигнал «касса без ключей») сразу раскрывает её.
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

<h1 class="phone-only">Кассы</h1>
<p class="lead muted">Способы оплаты: включение, ключи, порядок и пределы сумм. Ключи хранятся зашифрованными.</p>

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

<div class="list">
  {#each rows as g (g.name)}
    <section class="gw" id={'gw-' + g.name} class:open={open.includes(g.name)}>
      <div class="head">
        <span class="ic"><Icon name="rub" /></span>
        <div class="grow">
          <b>{g.title}</b>
          <small>{g.lastPaid === 'оплат не было' ? 'оплат не было' : `последняя оплата ${g.lastPaid}`}{g.pending ? `, ждут ответа ${g.pending}` : ''}</small>
        </div>
        <span class="state">
          <!-- Ключи метят проблемой только у включённой кассы: выключенная без ключей просто не настроена. -->
          <Pill tone={!g.enabled ? 'muted' : g.canEnable ? 'ok' : 'warn'}>{g.state}</Pill>
          {#if !g.canEnable && !g.enabled}<Pill tone="muted">{g.keys}</Pill>{/if}
        </span>
        {#if g.enabled || g.canEnable}
          <span class="sw"><Toggle checked={g.enabled} label={g.enabled ? 'Включена' : 'Выключена'} onchange={(on) => toggle(g.name, on)} /></span>
        {:else}
          <span class="muted sw">Сначала заполните ключи</span>
        {/if}
        <button type="button" class="quiet more" aria-expanded={open.includes(g.name)} onclick={() => flip(g.name)}
          >Настроить<Icon name={open.includes(g.name) ? 'chevu' : 'chevd'} size={14} /></button
        >
      </div>
      {#if open.includes(g.name)}
        <div class="body">
          {#each g.settings as s (s.key)}<SettingField {s} onsaved={load} />{/each}
        </div>
      {/if}
    </section>
  {:else}
    <p class="muted">Касс нет.</p>
  {/each}
</div>

<style>
  .phone-only {
    display: none;
  }
  .lead {
    max-width: 640px;
    margin: 0 0 20px;
  }
  .list {
    max-width: 960px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    overflow: hidden;
  }
  .gw + .gw {
    border-top: 1px solid var(--rule-2);
  }
  .head {
    display: flex;
    align-items: center;
    gap: 14px;
    min-height: 64px;
    padding: 10px 16px;
  }
  .gw.open .head {
    background: var(--fill-1);
  }
  .ic {
    display: grid;
    flex: none;
    place-items: center;
    width: 30px;
    height: 30px;
    border-radius: var(--r-s);
    background: var(--fill-2);
    color: var(--ink-2);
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
  .state {
    display: flex;
    gap: 6px;
  }
  .state :global(.pill) {
    margin-left: 0;
  }
  .sw {
    display: flex;
    justify-content: flex-end;
    width: 190px;
  }
  .sw :global(.toggle) {
    padding: 0;
  }
  .sw :global(.toggle-text) {
    color: var(--ink-2);
    font-size: 13px;
  }
  .more {
    color: var(--ink-2);
  }
  .body {
    padding: 4px 16px 8px 60px;
    border-top: 1px solid var(--rule-2);
  }
  @media (max-width: 760px) {
    .phone-only {
      display: block;
      margin: 0 0 8px;
      font-size: 24px;
    }
    .head {
      flex-wrap: wrap;
      gap: 10px 14px;
    }
    .state {
      order: 4;
      width: 100%;
      padding-left: 44px;
    }
    .sw {
      order: 5;
      justify-content: flex-start;
      width: auto;
      padding-left: 44px;
    }
    .more {
      order: 6;
      margin-left: auto;
    }
    .body {
      padding-left: 16px;
    }
  }
</style>
