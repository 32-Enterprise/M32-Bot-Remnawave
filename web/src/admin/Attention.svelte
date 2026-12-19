<script lang="ts">
  import type { AdminAttention } from '../lib/types.gen'
  import { api, errText } from './api'
  import { signalView, sortSignals, type Signal } from './attentionView'
  import Card from './ui/Card.svelte'
  import Icon from './ui/Icon.svelte'

  // «Нужно внимание» на Сводке, единственное место этих фраз: сигналы ядра по правам админа, у каждого пояснение
  // и кнопка экрана решения, первая главная. Сигналов нет: одна строка «Всё в порядке».
  // count отдаёт число плашек экрану для строки под заголовком, пока ответа нет, null.
  let { count = $bindable(null) }: { count?: number | null } = $props()
  let items = $state<Signal[] | null>(null)
  let error = $state('')

  $effect(() => {
    api<AdminAttention>('GET', '/attention')
      .then((r) => {
        items = sortSignals(r.items.map((s) => signalView(s, new Date())))
        count = items.length
      })
      .catch((e: unknown) => (error = errText(e)))
  })
</script>

<div class="attn">
  <Card title="Нужно внимание" id="attn-h">
    {#snippet actions()}{#if items?.length}<span class="n">{items.length}</span>{/if}{/snippet}
    {#if error}
      <p class="line err">{error}</p>
    {:else if items && items.length === 0}
      <p class="line"><Icon name="check" size={14} />Всё в порядке</p>
    {:else if items}
      <ul>
        {#each items as s, i (s.key)}
          <li class="att">
            <span class="ic" class:warn={s.tone !== 'accent'}><Icon name={s.icon} /></span>
            <div class="att-b">
              <b>{s.title}</b>
              <p>
                {s.text}
                {#each s.users as u, j (u.id)}{j ? ', ' : ' '}<a href={u.href}>{u.id}</a>{/each}
              </p>
              <div class="go"><a class="btn sm" class:primary={i === 0} href={s.href}>{s.action}</a></div>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  </Card>
</div>

<style>
  .n {
    min-width: 20px;
    padding: 0 6px;
    border-radius: var(--r-xs);
    background: var(--n4);
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 500;
    line-height: 20px;
    text-align: center;
    font-variant-numeric: tabular-nums;
  }
  ul {
    display: grid;
    gap: 0;
    margin: -4px 0 0;
    padding: 0;
    list-style: none;
  }
  .att {
    display: grid;
    grid-template-columns: 32px minmax(0, 1fr);
    gap: 12px;
    padding: 14px 0;
    border-top: 1px solid var(--rule-2);
  }
  .att:first-child {
    padding-top: 4px;
    border-top: 0;
  }
  .att:last-child {
    padding-bottom: 0;
  }
  .ic {
    display: grid;
    place-items: center;
    width: 32px;
    height: 32px;
    border-radius: var(--r-s);
    background: var(--n3);
    color: var(--ink-2);
  }
  .ic.warn {
    background: var(--warn-bg);
    color: var(--warn-fg);
  }
  b {
    display: block;
    font-size: 14px;
    font-weight: 500;
    line-height: 1.4;
  }
  p {
    margin: 2px 0 10px;
    color: var(--ink-3);
    font-size: 13px;
    line-height: 1.45;
  }
  .line {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    color: var(--ink-2);
  }
  .line.err {
    color: var(--danger-fg);
  }
  .line :global(svg) {
    color: var(--ok);
  }
</style>
