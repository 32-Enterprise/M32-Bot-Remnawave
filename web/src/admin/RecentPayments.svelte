<script lang="ts">
  import type { AdminPaymentList } from '../lib/types.gen'
  import { api, errText } from './api'
  import { payView, type PayRow } from './paymentsView'
  import { initialOf } from './usersView'
  import Pill from './ui/Pill.svelte'

  // Последние платежи на сводке: лента из первой страницы «Платежей», от свежих к старым. Не зависит от периода.
  const LIMIT = 6

  let rows = $state<PayRow[]>([])
  let error = $state('')
  let loaded = $state(false)

  $effect(() => {
    api<AdminPaymentList>('GET', '/payments')
      .then((res) => (rows = res.items.slice(0, LIMIT).map(payView)))
      .catch((e: unknown) => (error = errText(e)))
      .finally(() => (loaded = true))
  })
</script>

<section class="box recent">
  <header class="recent-head">
    <h2>Последние платежи</h2>
    <a href="#/payments">Все платежи</a>
  </header>
  {#if error}
    <p class="err">{error}</p>
  {:else if loaded && rows.length === 0}
    <p class="muted">Платежей пока нет. Первый появится здесь, как только абонент оплатит тариф.</p>
  {:else}
    <ul>
      {#each rows as p (p.id)}
        {@const ini = initialOf(p.user, p.userId)}
        <li>
          <span class="initial t{ini.hue}" aria-hidden="true">{ini.letter}</span>
          <span class="who-col">
            <a href={'#/users/' + p.userId}>{p.user}</a>
            <small>{p.gateway}, {p.created}</small>
          </span>
          <span class="sum num">{p.amount}</span>
          <Pill tone={p.tone}>{p.status}</Pill>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .recent-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 8px;
  }
  .recent-head h2 {
    margin: 0;
  }
  .recent-head a {
    font-size: 13px;
    text-decoration: none;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto auto;
    align-items: center;
    gap: 12px;
    padding: 10px 0;
    border-top: 1px solid var(--line);
  }
  li:first-child {
    border-top: 0;
  }
  .who-col {
    display: grid;
    min-width: 0;
  }
  .who-col a {
    color: var(--text);
    font-weight: 500;
    text-decoration: none;
  }
  .who-col a:hover {
    color: var(--link);
    text-decoration: underline;
  }
  .who-col small {
    overflow: hidden;
    color: var(--hint);
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .sum {
    font-weight: 600;
    white-space: nowrap;
  }
  li :global(.pill) {
    justify-self: end;
    margin-left: 0;
  }
</style>
