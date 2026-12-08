<script lang="ts">
  import type { CardView } from './userCardView'

  // Вкладка «Журнал» карточки абонента: действия админов с абонентом и согласия на автоплатёж.
  let { view }: { view: CardView } = $props()
</script>

<section aria-labelledby="u-log">
  <h2 id="u-log">Действия админов</h2>
  {#if view.audit.length}
    <ol>
      {#each view.audit as a (a.id)}
        <li>
          <span class="t">{a.when}</span>
          <span>{a.action}{a.details ? `: ${a.details}` : ''}<small> {a.admin}</small></span>
        </li>
      {/each}
    </ol>
  {:else}
    <p class="none">Записей нет</p>
  {/if}
</section>

{#if view.consents.length}
  <section aria-labelledby="u-cons">
    <h2 id="u-cons">Согласия на автоплатёж</h2>
    <ol>
      {#each view.consents as x (x.id)}
        <li>
          <span class="t">{x.when}</span>
          <span>{x.title}<small class="terms">{x.terms}</small></span>
        </li>
      {/each}
    </ol>
  </section>
{/if}

<style>
  section + section {
    margin-top: 28px;
  }
  h2 {
    margin: 0 0 8px;
  }
  ol {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    grid-template-columns: 96px minmax(0, 1fr);
    gap: 12px;
    padding: 10px 0;
    border-top: 1px solid var(--rule-2);
    color: var(--ink-2);
    font-size: 13px;
  }
  .t {
    color: var(--ink-3);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  small {
    color: var(--ink-3);
    font-size: 12px;
  }
  .terms {
    display: block;
  }
  .none {
    margin: 0;
    color: var(--ink-3);
    font-size: 13px;
  }
</style>
