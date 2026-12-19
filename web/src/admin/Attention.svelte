<script lang="ts">
  import type { AdminAttention } from '../lib/types.gen'
  import { api, errText } from './api'
  import { signalView, sortSignals, type Signal } from './attentionView'
  import Card from './ui/Card.svelte'
  import Icon from './ui/Icon.svelte'

  // «Нужно внимание» на Сводке, единственное место этих фраз: сигналы ядра по правам админа плашками, срочное сверху.
  // У плашки цвет повода, суть, пояснение и своя кнопка экрана решения. Сигналов нет: одна строка «Всё в порядке».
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
      <p class="line"><Icon name="check" size={16} />Всё в порядке</p>
    {:else if items}
      <ul>
        {#each items as s (s.key)}
          <li class="plate {s.tone}">
            <span class="ic"><Icon name={s.icon} /></span>
            <div class="txt">
              <b>{s.title}</b>
              <p>
                {s.text}
                {#each s.users as u, j (u.id)}{j ? ', ' : ' '}<a href={u.href}>{u.id}</a>{/each}
              </p>
            </div>
            <a class="btn sm go" class:primary={s.tone === 'accent'} href={s.href}>{s.action}</a>
          </li>
        {/each}
      </ul>
    {/if}
  </Card>
</div>

<style>
  .attn {
    container-type: inline-size;
  }
  .n {
    min-width: 22px;
    padding: 0 7px;
    border-radius: var(--r-pill);
    background: var(--fill-2);
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 600;
    line-height: 22px;
    text-align: center;
    font-variant-numeric: tabular-nums;
  }
  ul {
    display: grid;
    gap: 10px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  /* Плашка как предупреждение в Mini App: фон цветом повода, значок в белом круге, суть цветом повода, пояснение,
     своя кнопка. В узкой колонке кнопка под текстом, в широкой справа. */
  .plate {
    display: grid;
    grid-template-columns: 32px minmax(0, 1fr);
    gap: 10px 12px;
    padding: 14px;
    border-radius: var(--r-l);
  }
  .plate.danger {
    background: var(--danger-bg);
    box-shadow: inset 0 0 0 1px var(--danger-line);
  }
  .plate.warn {
    background: var(--warn-bg);
    box-shadow: inset 0 0 0 1px var(--warn-line);
  }
  .plate.accent {
    background: var(--accent-bg);
    box-shadow: inset 0 0 0 1px var(--rule-2);
  }
  .ic {
    display: grid;
    place-items: center;
    width: 32px;
    height: 32px;
    border-radius: 50%;
    background: var(--surface);
    color: var(--ink-2);
  }
  .danger .ic {
    color: var(--danger-fg);
  }
  .warn .ic {
    color: var(--warn-fg);
  }
  b {
    display: block;
    color: var(--ink);
    font-size: 15px;
    font-weight: 600;
    line-height: 1.4;
    letter-spacing: -0.01em;
  }
  .danger b {
    color: var(--danger-fg);
  }
  .warn b {
    color: var(--warn-fg);
  }
  p {
    margin: 2px 0 0;
    color: var(--ink-2);
    font-size: 13px;
    line-height: 1.45;
  }
  p a {
    color: var(--ink);
    text-decoration: underline;
  }
  .go {
    grid-column: 2;
    justify-self: start;
  }
  @container (min-width: 520px) {
    .plate {
      grid-template-columns: 32px minmax(0, 1fr) auto;
      align-items: center;
    }
    .ic {
      align-self: start;
    }
    .go {
      grid-column: 3;
    }
  }
  .line {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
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
