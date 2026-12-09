<script lang="ts">
  // Превью профиля бота по черновику: шапка профиля с именем и коротким описанием и пустой чат с описанием.
  // Цвета нейтральные: это набросок Telegram, а не его тема.
  let { name, short, about, photo, lang }: { name: string; short: string; about: string; photo: string; lang: string } = $props()

  const initial = $derived((name.trim()[0] ?? '?').toUpperCase())
</script>

<figure class="pv">
  <figcaption>Так увидят в Telegram, {lang}</figcaption>
  <div class="prof">
    <span class="av" aria-hidden="true">{#if photo}<img src={photo} alt="" />{:else}{initial}{/if}</span>
    <b class="nm">{name || 'Имя не задано'}</b>
    <span class="kind">бот</span>
    {#if short}<p class="short">{short}</p>{/if}
  </div>
  <div class="chat">
    <div class="intro">
      <b>Что умеет этот бот?</b>
      <p>{about || 'Описание не задано'}</p>
    </div>
  </div>
</figure>

<style>
  .pv {
    display: grid;
    gap: 12px;
    margin: 0;
  }
  figcaption {
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 500;
  }
  .prof {
    display: grid;
    justify-items: center;
    gap: 2px;
    padding: 20px 16px 16px;
    border-bottom: 1px solid var(--rule-2);
    text-align: center;
  }
  .av {
    display: grid;
    place-items: center;
    width: 72px;
    height: 72px;
    margin-bottom: 8px;
    overflow: hidden;
    border-radius: 50%;
    background: var(--n4);
    color: var(--ink-2);
    font-size: 28px;
    font-weight: 600;
  }
  .av img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .nm {
    font-size: 17px;
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  .kind {
    color: var(--ink-3);
    font-size: 13px;
  }
  .short {
    max-width: 300px;
    margin: 10px 0 0;
    font-size: 13px;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .chat {
    display: grid;
    place-items: center;
    min-height: 220px;
    padding: 24px 16px;
    border-radius: var(--r-m);
    background: var(--n2);
  }
  .intro {
    max-width: 280px;
    padding: 14px 16px;
    border-radius: 12px;
    background: var(--surface);
    box-shadow: 0 0 0 1px var(--rule-2);
    font-size: 13px;
  }
  .intro b {
    display: block;
    margin-bottom: 6px;
    font-size: 14px;
  }
  .intro p {
    margin: 0;
    color: var(--ink-2);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
</style>
