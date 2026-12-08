<script lang="ts">
  import type { AdminPayment, AdminPaymentList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { place } from './menu'
  import { rubles, shortDay } from './overviewView'
  import { payView } from './paymentsView'
  import Icon from './ui/Icon.svelte'
  import { initialOf } from './usersView'

  // Последние оплаты на сводке: первая страница оплаченных «Платежей», от свежих к старым, не зависит от периода.
  // На широком экране таблица, на телефоне строки с кассой и временем под именем.
  const LIMIT = 6

  let rows = $state<AdminPayment[]>([])
  let error = $state('')
  let loaded = $state(false)

  $effect(() => {
    api<AdminPaymentList>('GET', '/payments' + qs({ status: 'paid' }))
      .then((r) => (rows = r.items.slice(0, LIMIT)))
      .catch((e: unknown) => (error = errText(e)))
      .finally(() => (loaded = true))
  })

  const two = (n: number) => String(n).padStart(2, '0')
  // Сегодняшний платёж показывает время, прошлый день: число и месяц.
  function when(iso: string): string {
    const d = new Date(iso)
    const now = new Date()
    if (d.toDateString() === now.toDateString()) return `${two(d.getHours())}:${two(d.getMinutes())}`
    return shortDay(`${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}`)
  }

  const view = $derived(
    rows.map((p) => {
      const v = payView(p)
      return { ...v, ini: initialOf(v.user, p.user_id), sum: rubles(p.amount), time: when(p.created_at), userHref: place('users', String(p.user_id)) }
    }),
  )
</script>

<section class="last">
  <div class="sec-h">
    <h2>Последние платежи</h2>
    <a class="more" href={place('payments')}>Все платежи<Icon name="chev" size={14} /></a>
  </div>
  {#if error}
    <p class="err">{error}</p>
  {:else if loaded && view.length === 0}
    <p class="muted">Платежей пока нет. Первый появится здесь, как только абонент оплатит тариф.</p>
  {:else}
    <div class="wide">
      <table class="tbl">
        <thead><tr><th>Время</th><th>Абонент</th><th>Касса</th><th class="num">Сумма</th></tr></thead>
        <tbody>
          {#each view as p (p.id)}
            <tr>
              <td class="t" data-label="Время">{p.time}</td>
              <td data-label="Абонент"><a class="who" href={p.userHref}><span class="av v{p.ini.hue}" aria-hidden="true">{p.ini.letter}</span>{p.user}</a></td>
              <td class="ink2" data-label="Касса">{p.gateway}</td>
              <td class="amt" data-label="Сумма">{p.sum}<span class="cur">₽</span></td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <ul class="narrow">
      {#each view as p (p.id)}
        <li>
          <span class="av v{p.ini.hue}" aria-hidden="true">{p.ini.letter}</span>
          <span class="l"><a href={p.userHref}>{p.user}</a><small>{p.gateway}, {p.time}</small></span>
          <span class="amt">{p.sum} <span class="cur">₽</span></span>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .tbl td {
    height: 40px;
  }
  .tbl th:first-child,
  .tbl td:first-child {
    padding-left: 0;
  }
  .tbl th:last-child,
  .tbl td:last-child {
    padding-right: 0;
  }
  .who {
    font-weight: 500;
    text-decoration: none;
  }
  .ink2 {
    color: var(--ink-2);
  }
  .cur {
    margin-left: 2px;
    color: var(--ink-3);
    font-weight: 400;
  }
  .narrow {
    display: none;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  @media (max-width: 760px) {
    .last .sec-h {
      margin: 30px 0 4px;
    }
    .wide {
      display: none;
    }
    .narrow {
      display: block;
    }
  }
  li {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 56px;
    border-bottom: 1px solid var(--rule-2);
  }
  li .av {
    width: 32px;
    height: 32px;
  }
  .l {
    flex: 1;
    min-width: 0;
  }
  .l a {
    display: block;
    font-size: 14px;
    font-weight: 500;
    text-decoration: none;
  }
  .l small {
    display: block;
    overflow: hidden;
    color: var(--ink-3);
    font-size: 13px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  li .amt {
    font-size: 14px;
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
</style>
