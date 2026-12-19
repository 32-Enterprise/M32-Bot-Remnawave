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

  // Деньги / Кассы: касса строкой с состоянием, ключами, последней оплатой и выключателем, настройки кассы
  // раскрываются под строкой формой. Адрес #/money/gateways/<касса> (сигнал «касса без ключей») сразу раскрывает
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

<div class="list">
  {#each rows as g (g.name)}
    <section class="gw" id={'gw-' + g.name} class:open={open.includes(g.name)}>
      <div class="head">
        <span class="ic"><Icon name="rub" /></span>
        <div class="grow">
          <b>{g.title}</b>
          <small>{g.lastPaid === 'оплат не было' ? 'оплат не было' : `последняя оплата ${g.lastPaid}`}</small>
        </div>
        <span class="state">
          <!-- Одна метка на кассу. Ключи метят проблемой только у включённой кассы: выключенная без ключей просто
               не настроена, её метка говорит про ключи, а не «выключена». -->
          {#if !g.enabled && !g.canEnable}
            <Badge tone="muted">{g.keys}</Badge>
          {:else}
            <Badge tone={!g.enabled ? 'muted' : g.canEnable ? 'ok' : 'warn'}>{g.state}</Badge>
          {/if}
        </span>
        {#if g.enabled || g.canEnable}
          <span class="sw"><Switch checked={g.enabled} label="{g.title}: {g.enabled ? 'выключить' : 'включить'}" onchange={(on) => toggle(g.name, on)} /></span>
        {:else}
          <span class="sw none"></span>
        {/if}
        <button type="button" class="btn sm more" aria-expanded={open.includes(g.name)} onclick={() => flip(g.name)}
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
  .list {
    max-width: 960px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--surface);
    box-shadow: var(--card-shadow);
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
    background: var(--n2);
  }
  .ic {
    display: grid;
    flex: none;
    place-items: center;
    width: 32px;
    height: 32px;
    border-radius: var(--r-s);
    background: var(--n3);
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
    justify-content: flex-end;
    width: 160px;
  }
  .sw {
    display: flex;
    justify-content: flex-end;
    width: 44px;
  }
  .body {
    padding: 8px 16px 12px 62px;
    border-top: 1px solid var(--rule-2);
  }
  @media (max-width: 760px) {
    .head {
      flex-wrap: wrap;
      gap: 10px 14px;
    }
    .grow {
      flex: 1 1 calc(100% - 46px);
    }
    .state {
      order: 4;
      justify-content: flex-start;
      width: auto;
      margin-left: 46px;
    }
    .sw {
      order: 5;
      width: auto;
    }
    .sw.none {
      display: none;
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
