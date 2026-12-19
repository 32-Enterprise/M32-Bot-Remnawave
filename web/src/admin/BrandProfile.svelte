<script lang="ts">
  import { api, errText } from './api'
  import { toBase64 } from './appIconView'
  import { place } from './menu'
  import { session } from './session.svelte'
  import Line from './ui/Line.svelte'

  // Раздел «Профиль бота» на «Бренде»: как бот подписан в Telegram (имя из getMe и @имя) и кнопка, которая ставит
  // иконку бренда аватаром бота тем же запросом, что экран «Профиль бота» (/bot-profile/photo). Берётся
  // /app/icon.png текущей версии, размер и формат проверяет сервер. Нынешний аватар Telegram сюда не отдаёт: до новой
  // картинки в кружке буква имени. Описания по языкам и аватар из своего файла на экране «Профиль бота».
  let busy = $state(false)
  let error = $state('')
  let note = $state('')
  let photo = $state('')

  const name = $derived(session.me?.name_fallback ?? '')
  const user = $derived(session.me?.bot ?? '')
  const initial = $derived((name.trim()[0] ?? '?').toUpperCase())

  async function useIcon() {
    const url = session.me?.icon
    if (!url) return
    busy = true
    error = ''
    note = ''
    try {
      const res = await fetch(url, { credentials: 'same-origin' }).catch(() => null)
      if (!res?.ok) {
        error = 'Иконка не загрузилась, обновите страницу'
        return
      }
      await api('POST', '/bot-profile/photo', { data_base64: toBase64(new Uint8Array(await res.arrayBuffer())) })
      photo = url
      note = 'Иконка стала аватаром бота'
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }
</script>

<div class="rows">
  <div class="bot">
    <span class="av" aria-hidden="true">{#if photo}<img src={photo} alt="" />{:else}{initial}{/if}</span>
    <span class="tg"><b>{name || 'Бот'}</b>{#if user}<small>@{user}</small>{/if}</span>
    <button type="button" disabled={busy || !session.me?.icon} onclick={useIcon}>Поставить иконку аватаром</button>
  </div>
  {#if error}<p class="msg err" role="alert">{error}</p>{/if}
  {#if note}<p class="msg ok" role="status">{note}</p>{/if}
  <Line label="Описания и свой аватар" hint="Имя и описания по языкам, аватар из своего файла" href={place('profile')}>Профиль бота</Line>
</div>

<style>
  .rows {
    border-top: 1px solid var(--rule-2);
  }
  .bot {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px 14px;
    padding: 14px 0;
    border-bottom: 1px solid var(--rule-2);
  }
  /* Аватар кругом, как его рисует Telegram. */
  .av {
    display: grid;
    flex: none;
    place-items: center;
    width: 44px;
    height: 44px;
    overflow: hidden;
    border-radius: 50%;
    background: var(--n4);
    color: var(--ink-2);
    font-size: 20px;
    font-weight: 600;
  }
  .av img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .tg {
    display: grid;
    flex: 1;
    min-width: 140px;
  }
  .tg b {
    overflow: hidden;
    font-size: 14px;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tg small {
    color: var(--ink-3);
    font-size: 13px;
  }
  .msg {
    margin: 8px 0;
    font-size: 12px;
  }
</style>
