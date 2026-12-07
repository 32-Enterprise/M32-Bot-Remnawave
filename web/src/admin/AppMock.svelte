<script lang="ts">
  // Главный экран Mini App в макете раздела «Mini App»: герой цвета акцента с названием и сроком, лист с кнопкой
  // «Подключить», шкалами и строками, нижняя панель вкладок. Цвета палитры бренда, данные примерные.
  let { title, icon }: { title: string; icon: number } = $props()
</script>

<div class="phone app" data-mock="app">
  <div class="hero">
    <div class="bar"><span>9:41</span></div>
    <div class="app-name">
      <img src={`/app/icon.png?v=${icon}`} alt="" width="26" height="26" />
      <span class="mock-title">{title}</span>
    </div>
    <p class="days"><b>24</b> дня осталось</p>
    <span class="term"><span></span></span>
  </div>
  <div class="sheet">
    <span class="cta">Подключить</span>
    <span class="meter"><span>Трафик</span><span>12 из 100 ГБ</span></span>
    <span class="track"><span style:width="12%"></span></span>
    <span class="meter"><span>Устройства</span><span>2 из 3</span></span>
    <span class="track"><span style:width="66%"></span></span>
    <span class="renew"><span>Продлить</span><b>от 199 ₽</b></span>
    <span class="line"><span>История оплат</span><i></i></span>
    <span class="line"><span>Пригласить друга</span><i></i></span>
  </div>
  <nav class="tabs" aria-hidden="true">
    {#each ['Главная', 'Тарифы', 'Устройства', 'Ещё'] as t, i (t)}
      <span class:on={i === 0}><i></i>{t}</span>
    {/each}
  </nav>
</div>

<style>
  .hero {
    padding: 0 14px 30px;
    background: var(--accent);
    color: var(--accent-text);
  }
  .app-name {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 10px;
    font-size: 12px;
    font-weight: 650;
  }
  .days {
    margin: 14px 0 8px;
  }
  .days b {
    margin-right: 4px;
    font-size: 34px;
    font-weight: 700;
    line-height: 1;
    letter-spacing: -0.03em;
    font-variant-numeric: tabular-nums;
  }
  .term {
    display: block;
    height: 4px;
    border-radius: 2px;
    background: color-mix(in srgb, var(--accent-text) 30%, var(--accent));
  }
  .term span {
    display: block;
    width: 80%;
    height: 100%;
    border-radius: 2px;
    background: var(--accent-text);
  }
  .sheet {
    display: grid;
    flex: 1;
    align-content: start;
    gap: 6px;
    margin-top: -18px;
    padding: 14px 14px 10px;
    border-radius: 18px 18px 0 0;
    background: var(--surface);
  }
  .cta {
    margin-bottom: 6px;
    padding: 9px;
    border-radius: 10px;
    background: var(--accent);
    color: var(--accent-text);
    font-weight: 650;
    text-align: center;
  }
  .meter {
    display: flex;
    justify-content: space-between;
  }
  .meter span:first-child {
    color: var(--hint);
  }
  .track {
    display: block;
    height: 4px;
    margin-bottom: 4px;
    border-radius: 2px;
    background: var(--surface-2);
  }
  .track span {
    display: block;
    height: 100%;
    border-radius: 2px;
    background: var(--accent);
  }
  .renew {
    display: flex;
    justify-content: space-between;
    margin-top: 4px;
    padding: 8px 10px;
    border: 1px solid var(--line);
    border-radius: 10px;
  }
  .line {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 7px 2px 0;
  }
  .line i {
    width: 5px;
    height: 5px;
    border-top: 1.5px solid var(--hint);
    border-right: 1.5px solid var(--hint);
    transform: rotate(45deg);
  }
  .tabs {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    padding: 6px 4px 12px;
    border-top: 1px solid var(--line);
    background: var(--surface);
    color: var(--hint);
    font-size: 9px;
    text-align: center;
  }
  .tabs span {
    display: grid;
    justify-items: center;
    gap: 3px;
  }
  .tabs i {
    width: 14px;
    height: 14px;
    border: 1.5px solid currentColor;
    border-radius: 4px;
  }
  .tabs .on {
    color: var(--accent);
    font-weight: 650;
  }
  .tabs .on i {
    background: var(--accent);
  }
  .app-name img {
    border-radius: 50%;
  }
  .mock-title {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .bar {
    padding: 6px 2px 2px;
    font-size: 10px;
    font-weight: 600;
  }
</style>
