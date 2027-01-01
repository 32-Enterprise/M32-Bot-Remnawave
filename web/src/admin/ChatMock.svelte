<script lang="ts">
  import type { AdminScreenPhotoFile } from '../lib/types.gen'
  import { api } from './api'

  // Чат с ботом в макете «Бренда»: в режиме app сообщение с кнопкой «Открыть», иначе меню бота
  // кнопками; внизу кнопка меню (Mini App или список команд). Цвета палитры бренда, данные примерные.
  // photo это номер версии своего фото над кнопкой «Открыть», 0: фото нет. Склад фото отдаёт его JSON-ом,
  // поэтому картинка берёт data-адрес из ответа; склад не ответил, превью остаётся без фото.
  let { title, on, menu, icon, photo }: { title: string; on: boolean; menu: boolean; icon: number; photo: number } = $props()

  let photoSrc = $state('')
  $effect(() => {
    const version = photo
    photoSrc = ''
    if (!version) return
    let alive = true
    api<AdminScreenPhotoFile>('GET', '/design/photo/app')
      .then((f) => {
        if (alive) photoSrc = `data:${f.mime};base64,${f.data_base64}`
      })
      .catch(() => {})
    return () => {
      alive = false
    }
  })

  const menuRows = [
    ['Моя подписка', 'Подключить'],
    ['Купить или продлить', 'Баланс'],
    ['Помощь'],
  ]
</script>

<div class="chat" data-mock="chat">
  <header class="chat-head">
    <img src={`/app/icon.png?v=${icon}`} alt="" width="28" height="28" />
    <span><b>{title}</b><small>бот</small></span>
  </header>
  <div class="thread">
    {#if on}
      <div class="msg">
        {#if photoSrc}<img class="photo" src={photoSrc} alt="" />{/if}
        <b class="msg-title">{title}</b>
        <span class="kv"><span>Подписка</span><span>до 29.12</span></span>
        <span class="kv"><span>Устройства</span><span>2 из 3</span></span>
      </div>
      <div class="keys">
        <span class="key main">Открыть {title}</span>
        <span class="key">Поддержка</span>
      </div>
    {:else}
      <div class="msg">
        <b class="msg-title">Главное меню</b>
        <span class="kv"><span>Подписка</span><span>до 29.12</span></span>
        <span class="kv"><span>Баланс</span><span>350 ₽</span></span>
      </div>
      <div class="keys">
        {#each menuRows as row, i (i)}
          <div class="key-row">{#each row as k (k)}<span class="key">{k}</span>{/each}</div>
        {/each}
      </div>
    {/if}
  </div>
  <footer class="input">
    {#if menu}
      <span class="menu-btn app">{title}</span>
    {:else}
      <span class="menu-btn"><i></i>Меню</span>
    {/if}
    <span class="compose">Сообщение</span>
  </footer>
</div>

<style>
  .chat {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    font-size: 12px;
    line-height: 1.35;
  }
  .chat-head {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 12px 8px;
    border-bottom: 1px solid var(--line);
    background: var(--surface);
  }
  .chat-head img {
    border-radius: 50%;
  }
  .chat-head span {
    display: grid;
    min-width: 0;
  }
  .chat-head b {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .chat-head small {
    color: var(--hint);
    font-size: 10px;
  }
  .thread {
    display: flex;
    flex: 1;
    flex-direction: column;
    justify-content: flex-end;
    gap: 4px;
    padding: 10px;
    background: var(--surface-2);
  }
  .msg {
    display: grid;
    gap: 4px;
    padding: 8px 10px;
    border-radius: 12px 12px 12px 4px;
    background: var(--surface);
  }
  .photo {
    width: 100%;
    aspect-ratio: 2 / 1;
    margin-bottom: 2px;
    border-radius: 8px;
    object-fit: cover;
  }
  .msg-title {
    font-size: 12px;
  }
  .kv {
    display: flex;
    justify-content: space-between;
    gap: 8px;
  }
  .kv span:first-child {
    color: var(--hint);
  }
  .keys,
  .key-row {
    display: grid;
    gap: 4px;
  }
  .key-row {
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
  }
  .key {
    overflow: hidden;
    padding: 6px 4px;
    border-radius: 8px;
    background: var(--surface);
    font-weight: 600;
    text-align: center;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .key.main {
    background: var(--accent);
    color: var(--accent-text);
  }
  .input {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 10px 14px;
    background: var(--surface);
  }
  .menu-btn {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: 4px;
    max-width: 50%;
    overflow: hidden;
    padding: 4px 9px;
    border-radius: 999px;
    background: var(--surface-2);
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .menu-btn i {
    width: 9px;
    height: 7px;
    border-block: 1.5px solid currentColor;
  }
  .menu-btn.app {
    display: block;
    background: var(--accent);
    color: var(--accent-text);
  }
  .compose {
    flex: 1;
    color: var(--hint);
  }
</style>
