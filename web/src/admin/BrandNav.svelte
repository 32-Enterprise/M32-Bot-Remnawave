<script lang="ts">
  // Разделы «Бренда» сегментами над настройками: нажатие ведёт к разделу, выбран раздел, который сейчас вверху
  // окна. Адрес страницы не меняется: в нём экран админки. Пока лист плывёт к нажатому разделу, прокрутка
  // выбор не перебивает.
  let { parts }: { parts: { id: string; nav: string }[] } = $props()

  let current = $state('')
  let hold = 0

  function go(id: string) {
    current = id
    hold = Date.now() + 1000
    document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  // Выбран последний раздел, чей верх поднялся под сегменты; в самом низу листа последний раздел.
  function spy() {
    if (Date.now() < hold) return
    const end = scrollY > 0 && innerHeight + scrollY >= document.documentElement.scrollHeight - 2
    let at = parts[0]?.id ?? ''
    for (const p of parts) {
      const top = document.getElementById(p.id)?.getBoundingClientRect().top
      if (top !== undefined && (end || top <= 120)) at = p.id
    }
    current = at
  }

  $effect(() => {
    spy()
    addEventListener('scroll', spy, { passive: true })
    return () => removeEventListener('scroll', spy)
  })
</script>

<nav class="jump" aria-label="Разделы экрана">
  <div class="seg">
    {#each parts as p (p.id)}
      <button type="button" aria-current={current === p.id ? 'true' : undefined} onclick={() => go(p.id)}>{p.nav}</button>
    {/each}
  </div>
</nav>

<style>
  /* Сегменты едут с листом наверху окна, под ними прокручиваются настройки. */
  .jump {
    position: sticky;
    top: 0;
    z-index: 2;
    margin-bottom: 8px;
    padding: 10px 0;
    background: var(--sheet);
  }
  .seg {
    max-width: 100%;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .seg button {
    flex: none;
  }
  .seg button[aria-current='true'] {
    background: var(--seg-on);
    color: var(--ink);
    box-shadow: 0 1px 2px color-mix(in srgb, black 8%, transparent);
  }
  @media (max-width: 900px) {
    .jump {
      top: 56px;
    }
  }
</style>
