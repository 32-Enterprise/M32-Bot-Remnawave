<script lang="ts">
  import type { AdminMaintenance } from '../lib/types.gen'
  import { api, errText } from './api'
  import { maintenanceView } from './maintenanceView'
  import Field from './ui/Field.svelte'
  import Badge from './ui/Badge.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import { trackPending } from './ui/confirms.svelte'

  let st = $state<AdminMaintenance | null>(null)
  let text = $state('')
  let error = $state('')
  let note = $state('')
  let busy = $state(false)

  const view = $derived(st ? maintenanceView(st) : null)

  async function load() {
    try {
      st = await api<AdminMaintenance>('GET', '/maintenance')
      text = st.text
    } catch (e) {
      error = errText(e)
    }
  }

  // on: включить или выключить работы, текст уходит вместе с ним. Новый текст ждёт «Да», плашка в шапке.
  async function send(on: boolean) {
    error = ''
    note = ''
    busy = true
    try {
      st = await api<AdminMaintenance>('POST', '/maintenance', { on, text })
      trackPending(st)
      note = maintenanceView(st).note
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Техработы" note="Абоненты видят текст о работах, админы пользуются ботом. Оплаты и панель работают.">
  {#snippet action()}
    {#if view}
      <button class={view.next ? 'primary' : 'danger'} disabled={busy} onclick={() => send(view.next)}>{view.button}</button>
    {/if}
  {/snippet}
</ScreenHead>

{#if error}<p class="err">{error}</p>{/if}

{#if view && st}
  <p class="now">Сейчас<Badge tone={st.on ? 'warn' : 'ok'}>{st.on ? 'техработы идут' : 'обычный режим'}</Badge></p>
  <div class="split">
    <section class="box">
      <Field label="Текст для абонентов" id="mt" hint="Новый текст видят все абоненты, поэтому он ждёт «Да» в боте">
        <textarea id="mt" bind:value={text}></textarea>
      </Field>
      <div class="row">
        <button disabled={busy || text === st.text} onclick={() => send(st!.on)}>Сохранить текст</button>
        {#if note}<span class="ok">{note}</span>{/if}
      </div>
    </section>
    <figure class="pv">
      <figcaption>Так увидит абонент</figcaption>
      <div class="chat"><p class="bub">{text || 'Текст не задан'}</p></div>
    </figure>
  </div>
{/if}

<style>
  .now {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0 0 16px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .pv {
    display: grid;
    gap: 10px;
    margin: 0;
  }
  figcaption {
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 500;
  }
  .chat {
    padding: 20px 16px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--n2);
  }
  .bub {
    max-width: 320px;
    margin: 0;
    padding: 8px 12px;
    border-radius: 12px 12px 12px 4px;
    background: var(--surface);
    box-shadow: 0 0 0 1px var(--rule-2);
    font-size: 14px;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
</style>
