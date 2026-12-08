<script lang="ts">
  import type { StyleName } from '../app/styles/names'
  import ChatMock from './ChatMock.svelte'
  import KabPhone from './KabPhone.svelte'
  import { shownName } from './miniappView'

  // Колонка с телефоном в разделе «Mini App»: что видит абонент. Чат с ботом (как отвечает бот в нынешнем режиме)
  // или кабинет: главная выбранного вида настоящим кодом вида на примере, в палитре бренда и теме админки.
  // Всё по несохранённым правкам слева: название, вид, режим.
  let {
    on,
    menu,
    name,
    style,
    icon = 0,
    photo = 0,
  }: { on: boolean; menu: boolean; name: string; style: StyleName; icon?: number; photo?: number } = $props()

  let chat = $state(false)
  const title = $derived(shownName(name))
</script>

<div class="stage-in">
  <div class="seg" role="group" aria-label="Что показать на телефоне">
    <button type="button" aria-pressed={chat} onclick={() => (chat = true)}>{on ? 'Чат с ботом' : 'Сейчас: чат'}</button>
    <button type="button" aria-pressed={!chat} onclick={() => (chat = false)}>{on ? 'Mini App' : 'После включения'}</button>
  </div>
  <div class="phone">
    <div class="scr">
      <span class="isl" aria-hidden="true"></span>
      <div class="sbar" aria-hidden="true"><span>9:41</span><span>5G</span></div>
      {#if chat}
        <ChatMock {title} {on} {menu} {icon} {photo} />
      {:else}
        <div class="tgbar" data-mock="app">
          <span class="tgb">Закрыть</span>
          <span class="nm"><img src={`/app/icon.png?v=${icon}`} alt="" width="18" height="18" /><span class="mock-title">{title}</span></span>
          <span class="tgb" aria-hidden="true">···</span>
        </div>
        <div class="slot"><KabPhone {style} {name} /></div>
      {/if}
    </div>
  </div>
  <p class="cap">
    {#if chat}
      {on ? 'Так бот отвечает абоненту сейчас.' : 'Так бот отвечает сейчас, без Mini App.'} Название и фото берутся из настроек слева.
    {:else}
      {on ? 'Так абонент видит кабинет.' : 'Так абонент увидит кабинет после включения.'} Название, иконка, вид и цвет берутся из настроек
      слева.
    {/if}
  </p>
</div>

<style>
  .stage-in {
    position: sticky;
    top: 80px;
    display: flex;
    flex-direction: column;
    align-items: center;
  }
  .seg {
    margin-bottom: 22px;
  }
  .phone {
    width: 320px;
    height: 664px;
    padding: 9px;
    border-radius: 48px;
    background: color-mix(in oklab, black 86%, var(--text));
    box-shadow:
      0 0 0 1px color-mix(in srgb, var(--line) 70%, transparent),
      0 1px 2px color-mix(in srgb, black 14%, transparent);
  }
  .scr {
    position: relative;
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    overflow: hidden;
    border-radius: 40px;
    background: var(--bg);
    color: var(--text);
  }
  .isl {
    position: absolute;
    z-index: 3;
    top: 10px;
    left: 50%;
    width: 92px;
    height: 26px;
    border-radius: 14px;
    background: black;
    transform: translateX(-50%);
  }
  .sbar {
    display: flex;
    flex: none;
    align-items: flex-end;
    justify-content: space-between;
    height: 44px;
    padding: 0 26px 4px;
    background: var(--surface);
    font-size: 13px;
    font-weight: 600;
  }
  .tgbar {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    height: 40px;
    padding: 0 14px;
    background: var(--surface);
    font-size: 13px;
  }
  .tgb {
    display: flex;
    align-items: center;
    height: 28px;
    padding: 0 12px;
    border-radius: 14px;
    background: var(--fill-2);
    font-weight: 500;
  }
  .nm {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    font-weight: 600;
  }
  .nm img {
    flex: none;
    border-radius: 5px;
  }
  .mock-title {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .slot {
    position: relative;
    flex: 1;
    min-height: 0;
    overflow: hidden;
  }
  .cap {
    max-width: 340px;
    margin: 18px 0 0;
    color: var(--ink-3);
    font-size: 12px;
    line-height: 1.5;
    text-align: center;
  }
  @media (max-width: 760px) {
    .stage-in {
      position: static;
    }
  }
</style>
