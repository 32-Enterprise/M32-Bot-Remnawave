<script lang="ts">
  import Pill from './ui/Pill.svelte'
  import type { AdminPromo, AdminPromoList, AdminTariffList } from '../lib/types.gen'
  import { api, errText } from './api'
  import { formStale } from './catalogView'
  import { can } from './menu'
  import { emptyPromo, formToPromo, promoRow, promoToForm, type PromoForm, type PromoRow } from './promosView'
  import { session } from './session.svelte'
  import Field from './ui/Field.svelte'
  import Money from './ui/Money.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Table from './ui/Table.svelte'
  import Toggle from './ui/Toggle.svelte'
  import Toolbar from './ui/Toolbar.svelte'

  let items = $state<AdminPromo[]>([])
  let tariffs = $state<{ id: number; name: string }[]>([])
  let next = $state(0)
  let error = $state('')
  let note = $state('')
  let q = $state('')
  let form = $state<PromoForm | null>(null)
  let formError = $state('')
  let busy = $state(false)

  const names = $derived(Object.fromEntries(tariffs.map((t) => [t.id, t.name])) as Record<number, string>)
  const rows = $derived(items.map((p) => promoRow(p, names)).filter((r) => !q.trim() || r.code.toLowerCase().includes(q.trim().toLowerCase())))

  async function load(cursor: number) {
    try {
      const res = await api<AdminPromoList>('GET', '/promos' + (cursor ? `?cursor=${cursor}` : ''))
      items = cursor ? [...items, ...res.items] : res.items
      next = res.next
    } catch (e) {
      error = errText(e)
    }
  }

  // Тарифы нужны для кода на дни. Без права на тарифы список пуст: у кода остаётся его тариф по номеру.
  // Запрос без права сервер отклонит и запишет как попытку, поэтому его не шлём.
  async function loadTariffs() {
    if (!session.me || !can(session.me, 'tariffs')) {
      tariffs = []
      return
    }
    try {
      tariffs = (await api<AdminTariffList>('GET', '/tariffs')).tariffs.map((t) => ({ id: t.id, name: t.name }))
    } catch {
      tariffs = []
    }
  }

  function edit(p: AdminPromo | null) {
    form = p ? promoToForm(p) : emptyPromo()
    formError = ''
    note = ''
  }

  async function save(e: Event) {
    e.preventDefault()
    if (!form) return
    const { body, error: bad } = formToPromo(form)
    formError = bad
    if (!body) return
    busy = true
    try {
      await api('POST', form.id ? `/promos/${form.id}` : '/promos', body)
      note = form.id ? 'Промокод сохранён' : 'Промокод создан'
      form = null
      await load(0)
    } catch (err) {
      formError = errText(err)
      // Код успели изменить: список перечитан, и «Править» откроет его новую версию.
      if (formStale(err)) await load(0)
    } finally {
      busy = false
    }
  }

  async function toggle(id: number, active: boolean) {
    error = ''
    try {
      await api('POST', `/promos/${id}/active`, { active })
      await load(0)
    } catch (e) {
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
    void load(0)
    void loadTariffs()
  })
</script>

<ScreenHead title="Промокоды" note="Коды на дни подписки или деньги на баланс, со сроком и пределом активаций.">
  {#snippet action()}
    <button class="primary" onclick={() => edit(null)}>Новый промокод</button>
  {/snippet}
</ScreenHead>
{#if error}<p class="err" role="alert">{error}</p>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#if form}
  <section class="box">
    <h2>{form.id ? `Промокод ${form.code}` : 'Новый промокод'}</h2>
    <form class="form2" onsubmit={save}>
      <Field label="Код" id="pc-code" hint="6–32 знака: латиница, цифры, _ и -">
        <input id="pc-code" autocomplete="off" bind:value={form.code} />
      </Field>
      <Field label="Что даёт" id="pc-kind">
        <select id="pc-kind" bind:value={form.kind}>
          <option value="days">Дни подписки</option>
          <option value="money">Деньги на баланс</option>
        </select>
      </Field>
      {#if form.kind === 'days'}
        <Field label="Дней" id="pc-days">
          <input id="pc-days" inputmode="numeric" bind:value={form.days} />
        </Field>
        <Field label="Тариф" id="pc-tariff" hint="Если у абонента нет подписки, дни идут на этот тариф">
          <select id="pc-tariff" value={String(form.tariffId)} onchange={(e) => form && (form.tariffId = Number(e.currentTarget.value))}>
            <option value="0">Без тарифа</option>
            {#each tariffs as t (t.id)}<option value={String(t.id)}>{t.name}</option>{/each}
            {#if form.tariffId && !names[form.tariffId]}<option value={String(form.tariffId)}>Тариф {form.tariffId}</option>{/if}
          </select>
        </Field>
      {:else}
        <Money label="Сумма" id="pc-sum" bind:kop={form.kop} />
      {/if}
      <Field label="Активаций" id="pc-uses" hint="Сколько абонентов смогут ввести код, каждый по одному разу">
        <input id="pc-uses" inputmode="numeric" bind:value={form.maxUses} />
      </Field>
      <Field label="Действует до" id="pc-until" hint="Пусто: без срока. Включая этот день">
        <input id="pc-until" type="date" bind:value={form.until} />
      </Field>
      <div class="field wide flags">
        <Toggle label="Только новым" hint="Код примут только абоненты без платной подписки, пробный не в счёт" bind:checked={form.newOnly} />
        <Toggle label="Включён" bind:checked={form.active} />
      </div>
      {#if formError}<p class="err wide" role="alert">{formError}</p>{/if}
      <div class="row wide">
        <button class="primary" disabled={busy}>{form.id ? 'Сохранить' : 'Создать'}</button>
        <button type="button" disabled={busy} onclick={() => (form = null)}>Отмена</button>
      </div>
    </form>
  </section>
{/if}

<Toolbar bind:q placeholder="Найти код" onsearch={() => {}} />
{#snippet code(r: PromoRow)}<span class="code">{r.code}</span>{#if !r.active}<Pill>выключен</Pill>{/if}{/snippet}
{#snippet acts(r: PromoRow)}
  <div class="row acts">
    {#if r.link}<button class="quiet" onclick={() => copy(r.link)}>Ссылка</button>{/if}
    <button class="quiet" onclick={() => edit(r.promo)}>Править</button>
    <button class="quiet onoff" onclick={() => toggle(r.id, !r.active)}>{r.active ? 'Выключить' : 'Включить'}</button>
  </div>
{/snippet}
{#snippet firstPromo()}<button class="primary" onclick={() => edit(null)}>Создать промокод</button>{/snippet}
<Table
  {rows}
  key={(r) => r.id}
  empty={q ? 'Ничего не нашлось' : 'Промокодов пока нет: код даёт дни подписки или деньги на баланс'}
  emptyAction={q ? undefined : firstPromo}
  cols={[
    { label: 'Код', cell: code },
    { label: 'Даёт', num: true, text: (r) => r.gives },
    { label: 'Тариф', text: (r) => r.tariff },
    { label: 'Кому', text: (r) => r.who },
    { label: 'Активаций', num: true, text: (r) => r.uses },
    { label: 'До', text: (r) => r.until },
    { label: 'Действия', act: true, cell: acts },
  ]}
/>
{#if next}<p><button onclick={() => load(next)}>Ещё</button></p>{/if}

<style>
  h2 {
    margin-top: 0;
  }
  .wide {
    grid-column: 1 / -1;
  }
  .flags {
    gap: 0;
  }
  .acts {
    justify-content: flex-end;
    flex-wrap: nowrap;
  }
</style>
