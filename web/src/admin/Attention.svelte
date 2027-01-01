<script lang="ts">
  import type { AdminAttention } from '../lib/types.gen'
  import { api, errText } from './api'
  import { signalView, sortSignals, type Signal } from './attentionView'
  import Icon from './ui/Icon.svelte'

  // «Нужно внимание» на Сводке, единственное место этих фраз: сигналы ядра по правам админа строками, срочное сверху.
  // У строки значок цветом повода, суть, пояснение и ссылка на экран решения. Сигналов нет: одна строка «Всё в порядке».
  // count отдаёт число строк экрану для строки под заголовком, пока ответа нет, null.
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

<section class="attn" aria-labelledby="attn-h">
  <div class="sec-h">
    <h2 id="attn-h">Нужно внимание</h2>
    {#if items?.length}<span class="c">{items.length}</span>{/if}
  </div>
  {#if error}
    <p class="line err">{error}</p>
  {:else if items && items.length === 0}
    <p class="line"><Icon name="check" size={16} />Всё в порядке</p>
  {:else if items}
    <ul>
      {#each items as s (s.key)}
        <li class={s.tone}>
          <Icon name={s.icon} />
          <div class="txt">
            <b>{s.title}</b>
            <p>
              {s.text}
              {#each s.users as u, j (u.id)}{j ? ', ' : ' '}<a href={u.href}>{u.id}</a>{/each}
            </p>
            <a class="go" href={s.href}>{s.action}</a>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  ul {
    margin: 0;
    padding: 0;
    border-top: 1px solid var(--rule-2);
    list-style: none;
  }
  /* Строка: значок цветом повода, суть, пояснение и ссылка. Без заливки: красного и жёлтого на экране столько,
     сколько поводов. */
  li {
    display: grid;
    grid-template-columns: 18px minmax(0, 1fr);
    gap: 0 12px;
    padding: 12px 0;
    border-bottom: 1px solid var(--rule-2);
    color: var(--ink-3);
  }
  li :global(svg) {
    margin-top: 1px;
  }
  li.danger {
    color: var(--danger-fg);
  }
  li.warn {
    color: var(--warn-fg);
  }
  b {
    display: block;
    color: var(--ink);
    font-size: 14px;
    font-weight: 600;
  }
  .danger b {
    color: var(--danger-fg);
  }
  p {
    margin: 0;
    color: var(--ink-2);
    font-size: 13px;
  }
  p a {
    color: var(--ink);
    text-decoration: underline;
  }
  .go {
    display: inline-block;
    margin-top: 4px;
    font-size: 13px;
    font-weight: 500;
  }
  .line {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    padding: 12px 0;
    border-top: 1px solid var(--rule-2);
    color: var(--ink-2);
    font-size: 14px;
  }
  .line.err {
    color: var(--danger-fg);
  }
  .line :global(svg) {
    color: var(--ok);
  }
</style>
