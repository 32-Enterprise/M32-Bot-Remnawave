<script lang="ts">
  import type { AdminSquad, AdminTariff, AdminTariffList } from '../lib/types.gen'
  import { api, errText } from './api'
  import { gib, rub } from './format'
  import { emptyTariff, formStale, formToTariff, resets, squadChoices, tariffToForm, type TariffForm } from './catalogView'
  import { trackPending } from './ui/confirms.svelte'
  import { parseRub } from './ui/money'
  import Badge from './ui/Badge.svelte'
  import Field from './ui/Field.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Table from './ui/Table.svelte'
  import Toggle from './ui/Toggle.svelte'

  let tariffs = $state<AdminTariff[]>([])
  let squads = $state<AdminSquad[]>([])
  let squadsOk = $state(true)
  let form = $state<TariffForm | null>(null)
  let error = $state('')
  let note = $state('')

  const choices = $derived(form ? squadChoices(squads, form.squads) : [])

  async function load() {
    try {
      const res = await api<AdminTariffList>('GET', '/tariffs')
      tariffs = res.tariffs
      squads = res.squads
      squadsOk = res.squads_ok
    } catch (e) {
      error = errText(e)
    }
  }

  async function save(e: Event) {
    e.preventDefault()
    if (!form) return
    error = ''
    note = ''
    const r = formToTariff(form)
    if ('error' in r) {
      error = r.error
      return
    }
    try {
      const res = await api<AdminTariff>('POST', form.id ? `/tariffs/${form.id}` : '/tariffs', r.ok)
      // Цены ждут «Да» в боте: срок на плашке в шапке, после «Да» экран перечитается сам.
      note = trackPending(res) ? 'Цены изменятся после «Да» в боте' : 'Сохранено'
      form = null
      await load()
    } catch (err) {
      error = errText(err)
      // Тариф успели изменить: список перечитан, и «Править» откроет его новую версию.
      if (formStale(err)) await load()
    }
  }

  function toggle(uuid: string, on: boolean) {
    if (!form) return
    form.squads = on ? [...form.squads, uuid] : form.squads.filter((u) => u !== uuid)
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Тарифы" note="Что продаёт бот: сроки и цены, лимиты и сквады панели. Цены меняются после «Да» в боте.">
  {#snippet action()}
    {#if !form}<button class="primary" onclick={() => (form = emptyTariff())}>Новый тариф</button>{/if}
  {/snippet}
</ScreenHead>

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#snippet name(t: AdminTariff)}<b class="nm">{t.name}</b>{#if !t.active}<Badge>скрыт</Badge>{/if}{/snippet}
{#snippet prices(t: AdminTariff)}
  <span class="pers">{#each t.periods as p, i (i)}<span class="per">{p.days} дн. <b>{rub(p.price)}</b></span>{/each}</span>
{/snippet}
{#snippet edit(t: AdminTariff)}<button class="quiet" onclick={() => (form = tariffToForm(t))}>Править</button>{/snippet}

{#if form}
  <form onsubmit={save}>
    <section class="box">
      <h2>{form.id ? form.name || 'Тариф' : 'Новый тариф'}</h2>
      <div class="form2">
        <Field label="Название" id="tn" wide><input id="tn" bind:value={form.name} /></Field>
        <Field label="Трафик, ГБ" id="tt" hint="0 без лимита"><input id="tt" inputmode="decimal" bind:value={form.trafficGb} /></Field>
        <Field label="Устройств" id="td" hint="0 без лимита"><input id="td" inputmode="numeric" bind:value={form.devices} /></Field>
        <Field label="Сброс трафика" id="tr">
          <select id="tr" bind:value={form.reset}>{#each resets as r (r.id)}<option value={r.id}>{r.title}</option>{/each}</select>
        </Field>
        <Field label="Порядок" id="ts" hint="Меньше значит выше в списке"><input id="ts" inputmode="numeric" bind:value={form.sort} /></Field>
        <div class="field wide"><Toggle bind:checked={form.active} label="Показывать абонентам" /></div>
      </div>
    </section>

    <section class="box">
      <h2>Сроки и цены</h2>
      <div class="periods">
        {#each form.periods as p, i (i)}
          <div class="period">
            <label class="unit-in"><input aria-label="Дней" inputmode="numeric" bind:value={p.days} /><span>дн.</span></label>
            <label class="unit-in"
              ><input aria-label="Цена, ₽" inputmode="decimal" bind:value={p.price} aria-invalid={p.price.trim() !== '' && parseRub(p.price) === null} /><span
                >₽</span
              ></label
            >
            <button type="button" class="quiet" onclick={() => form?.periods.splice(i, 1)}>Убрать</button>
          </div>
        {/each}
      </div>
      <button type="button" class="quiet" onclick={() => form?.periods.push({ days: '', price: '' })}>Добавить срок</button>
    </section>

    <section class="box">
      <h2>Сквады панели</h2>
      {#if !squadsOk}<Note tone="warn">Панель не ответила: список сквадов недоступен.</Note>{/if}
      {#each choices as c (c.uuid)}
        <Toggle checked={c.on} label={c.name} onchange={(on) => toggle(c.uuid, on)} />
      {:else}
        <p class="muted">Сквадов нет.</p>
      {/each}
    </section>

    <div class="row">
      <button class="primary">Сохранить</button>
      <button type="button" class="quiet" onclick={() => (form = null)}>Отмена</button>
    </div>
  </form>
{:else}
  {#snippet firstTariff()}<button class="primary" onclick={() => (form = emptyTariff())}>Создать первый тариф</button>{/snippet}
  <Table
    rows={tariffs}
    key={(t) => t.id}
    empty="Тарифов пока нет: без тарифа бот не сможет продать подписку"
    emptyAction={firstTariff}
    cols={[
      { label: 'Название', cell: name },
      { label: 'Сроки и цены', wrap: true, cell: prices },
      { label: 'Трафик', text: (t) => gib(t.traffic_bytes) },
      { label: 'Устройств', num: true, text: (t) => (t.devices > 0 ? String(t.devices) : 'без лимита') },
      { label: 'Действия', act: true, cell: edit },
    ]}
  />
{/if}

<style>
  .nm {
    font-weight: 500;
  }
  .pers {
    display: inline-flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .per {
    padding: 2px 8px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-xs);
    color: var(--ink-3);
    white-space: nowrap;
  }
  .per b {
    color: var(--ink);
    font-weight: 500;
    font-variant-numeric: tabular-nums;
  }
  .periods {
    display: grid;
    gap: 8px;
    margin-bottom: 12px;
  }
  .period {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }
  .unit-in {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .unit-in input {
    width: 7.5em;
    font-variant-numeric: tabular-nums;
  }
  .unit-in span {
    color: var(--hint);
  }
</style>
