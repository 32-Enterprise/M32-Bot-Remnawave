<script lang="ts">
  import type { AdminAttention } from '../lib/types.gen'
  import { api, errText } from './api'
  import { signalView, type Signal } from './attentionView'
  import Icon from './ui/Icon.svelte'

  // «Нужно внимание»: сигналы ядра по правам админа, у каждого число, пояснение и кнопка экрана решения.
  // Первая кнопка главная. Сигналов нет: одна строка «Всё в порядке».
  let items = $state<Signal[] | null>(null)
  let error = $state('')

  $effect(() => {
    api<AdminAttention>('GET', '/attention')
      .then((r) => (items = r.items.map((s) => signalView(s, new Date()))))
      .catch((e: unknown) => (error = errText(e)))
  })
</script>

{#if error}
  <aside class="attn"><p class="line err">{error}</p></aside>
{:else if items && items.length === 0}
  <aside class="attn"><p class="line"><Icon name="check" size={14} cls="ok" />Всё в порядке</p></aside>
{:else if items}
  <aside class="attn warm" aria-labelledby="attn-h">
    <div class="attn-h"><h2 id="attn-h">Нужно внимание</h2><span class="n">{items.length}</span></div>
    {#each items as s, i (s.key)}
      <div class="att" class:first={i === 0}>
        <span class="ic" class:warn={s.warn}><Icon name={s.icon} /></span>
        <div class="att-b">
          <b>{s.title}</b>
          <p>
            {s.text}
            {#each s.users as u, j (u.id)}{j ? ', ' : ' '}<a href={u.href}>{u.id}</a>{/each}
          </p>
          <div class="go"><a class="btn sm" class:primary={i === 0} href={s.href}>{s.action}</a></div>
        </div>
        {#if i > 0}<span class="chev" aria-hidden="true"><Icon name="chev" /></span>{/if}
      </div>
    {/each}
  </aside>
{/if}

<style>
  .attn {
    position: relative;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--sheet);
    overflow: hidden;
  }
  .attn.warm {
    background:
      radial-gradient(130% 70% at 0% 0%, color-mix(in srgb, var(--warn) 9%, transparent), transparent 62%),
      var(--sheet);
  }
  .attn-h {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 16px 18px 8px;
  }
  .attn-h h2 {
    margin: 0;
  }
  .n {
    padding: 1px 6px;
    border-radius: var(--r-xs);
    background: var(--soft-warn);
    color: var(--warn-fg);
    font-size: 12px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .att {
    position: relative;
    display: grid;
    grid-template-columns: 28px minmax(0, 1fr);
    gap: 2px 12px;
    padding: 12px 18px 14px;
    border-top: 1px solid var(--rule-2);
  }
  .ic {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: var(--r-s);
    background: var(--fill-2);
    color: var(--ink-2);
  }
  .ic.warn {
    background: var(--soft-warn);
    color: var(--warn-fg);
  }
  b {
    display: block;
    font-size: 14px;
    font-weight: 500;
    line-height: 28px;
  }
  p {
    margin: -4px 0 8px;
    color: var(--ink-3);
    font-size: 13px;
    line-height: 1.45;
  }
  .go {
    display: flex;
    gap: 6px;
  }
  .chev {
    display: none;
  }
  .line {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    padding: 14px 18px;
    color: var(--ink-2);
    font-size: 13px;
  }
  p a {
    position: relative;
    z-index: 2;
  }
  @media (max-width: 760px) {
    .attn {
      border-radius: 14px;
    }
    .attn-h {
      padding: 14px 16px 6px;
    }
    .att {
      grid-template-columns: 32px minmax(0, 1fr) auto;
      align-items: center;
      padding: 12px 16px;
    }
    .att.first {
      align-items: start;
    }
    .ic {
      width: 32px;
      height: 32px;
      border-radius: var(--r-m);
    }
    b {
      line-height: 1.35;
    }
    p {
      margin: 1px 0 0;
    }
    /* Первая кнопка на всю ширину под пунктом, у остальных пункт целиком ведёт на экран решения. */
    .att.first .go {
      grid-column: 2 / -1;
      margin-top: 10px;
    }
    .att.first .go a {
      width: 100%;
      min-height: 44px;
      border-radius: var(--r-m);
      font-size: 14px;
    }
    .att:not(.first) .go a {
      position: absolute;
      inset: 0;
      z-index: 1;
      border: 0;
      background: none;
      color: transparent;
    }
    .chev {
      display: block;
      color: var(--ink-3);
    }
  }
</style>
