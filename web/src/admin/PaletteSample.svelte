<script lang="ts">
  import type { PaletteSideView } from '../lib/types.gen'

  // Живой пример кабинета одной стороной палитры: те же токены, что берёт кабинет, только внутри этой рамки.
  let { side, title }: { side: PaletteSideView; title: string } = $props()
</script>

<figure
  class="sample"
  style:--bg={side.bg}
  style:--surface={side.surface}
  style:--surface-2={side.surface2}
  style:--text={side.text}
  style:--hint={side.hint}
  style:--line={side.line}
  style:--accent={side.accent}
  style:--accent-text={side.accent_text}
  style:--link={side.link}
  style:--danger={side.danger}
  style:--ok={side.ok}
  style:--warn={side.warn}
>
  <figcaption>{title}</figcaption>
  <div class="card">
    <div class="head">
      <strong>Подписка</strong>
      <span class="state">активна</span>
    </div>
    <p class="hint">До 12 января, 2 устройства из 3</p>
    <div class="bar"><span></span></div>
    <span class="btn main">Продлить</span>
    <span class="btn second">Подключить устройство</span>
    <p class="foot"><span class="link">Поддержка</span> · <span class="bad">Платёж не прошёл</span></p>
  </div>
</figure>

<style>
  .sample {
    margin: 0;
    padding: 16px;
    border: 1px solid var(--line);
    border-radius: var(--radius);
    background: var(--bg);
    color: var(--text);
  }
  figcaption {
    margin-bottom: 10px;
    color: var(--hint);
    font-size: 12px;
  }
  .card {
    display: grid;
    gap: 8px;
    padding: 14px;
    border: 1px solid var(--line);
    border-radius: var(--radius);
    background: var(--surface);
  }
  .head {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .state {
    color: var(--ok);
    font-size: 13px;
  }
  .hint {
    margin: 0;
    color: var(--hint);
    font-size: 13px;
  }
  .bar {
    height: 6px;
    border-radius: 999px;
    background: var(--surface-2);
  }
  .bar span {
    display: block;
    width: 66%;
    height: 100%;
    border-radius: inherit;
    background: var(--accent);
  }
  .btn {
    display: block;
    border-radius: var(--radius-sm);
    padding: 7px 12px;
    font-weight: 500;
    text-align: center;
  }
  .main {
    border: 1px solid var(--accent);
    background: var(--accent);
    color: var(--accent-text);
  }
  .second {
    border: 1px solid var(--line);
    background: var(--surface-2);
    color: var(--text);
  }
  .foot {
    margin: 0;
    color: var(--hint);
    font-size: 13px;
  }
  .link {
    color: var(--link);
    text-decoration: underline;
  }
  .bad {
    color: var(--danger);
  }
</style>
