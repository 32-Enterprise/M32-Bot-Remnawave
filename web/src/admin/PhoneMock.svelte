<script lang="ts">
  import AppMock from './AppMock.svelte'
  import ChatMock from './ChatMock.svelte'
  import { shownName } from './miniappView'

  // Макет телефона на CSS для раздела «Mini App»: слева чат с ботом, справа главный экран Mini App. Всё цветами
  // палитры бренда, поэтому макет меняется вместе с палитрой и по несохранённому названию.
  let {
    name,
    on,
    menu,
    icon = 0,
    photo = 0,
  }: { name: string; on: boolean; menu: boolean; icon?: number; photo?: number } = $props()

  const title = $derived(shownName(name))
</script>

<div class="phones" aria-label="Макет: так увидит абонент">
  <figure>
    <ChatMock {title} {on} {menu} {icon} {photo} />
    <figcaption>{on ? 'Бот присылает кнопку «Открыть»' : 'Бот отвечает кнопками'}</figcaption>
  </figure>
  <figure class="second">
    <AppMock {title} {icon} />
    <figcaption>Mini App в палитре бренда</figcaption>
  </figure>
</div>

<style>
  .phones {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 236px));
    justify-content: center;
    gap: 20px;
  }
  figure {
    display: grid;
    gap: 10px;
    margin: 0;
  }
  .second {
    margin-top: 36px;
  }
  figcaption {
    color: var(--hint);
    font-size: 12px;
    text-align: center;
  }
  .phones :global(.phone) {
    display: flex;
    flex-direction: column;
    height: 470px;
    overflow: hidden;
    border: 7px solid var(--text);
    border-radius: 34px;
    background: var(--bg);
    font-size: 11px;
    line-height: 1.35;
  }
  @media (max-width: 520px) {
    .phones {
      grid-template-columns: minmax(0, 236px);
    }
    .second {
      margin-top: 0;
    }
  }
</style>
