<script lang="ts">
  import type { AdminMaintenance } from '../lib/types.gen'
  import { api, errText } from './api'
  import { maintenanceView } from './maintenanceView'
  import Field from './ui/Field.svelte'
  import Note from './ui/Note.svelte'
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
  <Note tone={st.on ? 'warn' : 'info'}>{view.status}</Note>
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
    <figure class="bubble">
      <figcaption>Так увидит абонент</figcaption>
      <p>{text || 'Текст не задан'}</p>
    </figure>
  </div>
{/if}

<style>
  .bubble {
    margin: 0;
    padding: 16px;
    border-radius: var(--radius);
    background: var(--surface-2);
  }
  figcaption {
    margin-bottom: 8px;
    color: var(--text); /* подсказка на surface-2 не читается: ядро держит её контраст только к фону и поверхности */
    font-size: 12px;
  }
  .bubble p {
    margin: 0;
    padding: 10px 12px;
    border-radius: var(--radius-sm);
    background: var(--surface);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
</style>
