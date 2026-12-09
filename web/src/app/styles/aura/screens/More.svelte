<script lang="ts">
  // «Ещё»: кто вошёл (фото из Telegram или буква), баланс с «Пополнить», друзья с приглашением, разделы строками,
  // поддержка, свои ссылки владельца (more.links) и документы.
  // Выключенных разделов нет (model/sections.ts).
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { openChat, openExternal, tgPhoto } from '../../../../lib/telegram'
  import { useApp } from '../../../context'
  import { featureOn, MORE_ACCOUNT, MORE_MONEY, supportLink, supportOn, supportPlace, visibleSections } from '../../../model/sections'
  import Logo from '../../../ui/Logo.svelte'
  import Friends from '../more/Friends.svelte'
  import Purse from '../more/Purse.svelte'
  import Icon from '../ui/Icon.svelte'
  import type { AuraIcon } from '../ui/icons'
  import Light from '../ui/Light.svelte'
  import { initial } from '../view'

  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const me = app.me
  const ICON: Record<string, AuraIcon> = { '/sub': 'shield', '/history': 'history', '/promo': 'ticket', '/gift': 'gift', '/link': 'in' }
  // Друзья своей карточкой выше, строкой они не повторяются.
  const rows = (features: string[]) => [...visibleSections(MORE_MONEY, features), ...visibleSections(MORE_ACCOUNT, features).filter((s) => s.to !== '/ref')]
  // Фото профиля из Telegram; не загрузилось: остаётся буква имени.
  let photo = $state(tgPhoto(tg))
</script>

<main class="more">
  <Light />
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(m)}
      {@const name = m.telegram_name || m.username || m.email}
      {@const sub = m.username && m.username !== name ? `@${m.username}` : m.email !== name ? m.email : ''}
      <header class="profile au-rise">
        {#if photo}
          <img class="ava" src={photo} alt="" referrerpolicy="no-referrer" onerror={() => (photo = '')} />
        {:else}
          <span class="ava" aria-hidden="true">{initial(name)}</span>
        {/if}
        <div class="who">
          <h1 class="name">{name}</h1>
          {#if sub}<p class="s">{sub}</p>{/if}
        </div>
      </header>
      {#if featureOn(m.features, 'balance')}<Purse balance={m.balance} lang={m.lang} />{/if}
      {#if featureOn(m.features, 'referrals')}<Friends lang={m.lang} />{/if}

      <ul class="au-group compact au-rise au-d3 first">
        {#each rows(m.features) as s (s.to)}
          <li>
            <button class="au-row" type="button" onclick={() => router.go(s.to)}>
              <span class="au-ico sm"><Icon name={ICON[s.to] ?? 'info'} size={20} /></span>
              <span class="txt"><span class="t">{$t(s.key)}</span></span>
              <span class="au-chev"><Icon name="chev" size={18} stroke={2} /></span>
            </button>
          </li>
        {/each}
      </ul>
      {#if supportOn(m) || (m.links ?? []).length > 0 || m.legal?.offer_url || m.legal?.privacy_url}
        <ul class="au-group compact au-rise au-d4 second">
          {#if supportOn(m)}
            {@const place = supportPlace(m)}
            <li>
              <button class="au-row" type="button" onclick={() => openChat(tg, win, supportLink(m))}>
                <span class="au-ico sm"><Icon name="chat" size={20} /></span>
                <span class="txt"><span class="t">{$t('app.tile_support')}</span></span>
                {#if place}<span class="val">{$t(place === 'bot' ? 'app.aura_in_chat' : 'app.aura_in_tg')}</span>
                {:else}<span class="au-chev"><Icon name="ext" size={18} stroke={2} /></span>{/if}
              </button>
            </li>
          {/if}
          {#each m.links ?? [] as l, k (k)}
            <li>
              <button class="au-row" type="button" onclick={() => openChat(tg, win, l.url)}>
                <span class="au-ico sm"><Icon name="link" size={20} /></span>
                <span class="txt"><span class="t">{l.text}</span></span>
                <span class="au-chev"><Icon name="ext" size={18} stroke={2} /></span>
              </button>
            </li>
          {/each}
          {#if m.legal?.offer_url}
            {@const url = m.legal.offer_url}
            <li>
              <button class="au-row" type="button" onclick={() => openExternal(tg, win, url)}>
                <span class="au-ico sm"><Icon name="doc" size={20} /></span>
                <span class="txt"><span class="t">{$t('app.legal_offer')}</span></span>
                <span class="au-chev"><Icon name="ext" size={18} stroke={2} /></span>
              </button>
            </li>
          {/if}
          {#if m.legal?.privacy_url}
            {@const url = m.legal.privacy_url}
            <li>
              <button class="au-row" type="button" onclick={() => openExternal(tg, win, url)}>
                <span class="au-ico sm"><Icon name="doc" size={20} /></span>
                <span class="txt"><span class="t">{$t('app.legal_privacy')}</span></span>
                <span class="au-chev"><Icon name="ext" size={18} stroke={2} /></span>
              </button>
            </li>
          {/if}
        </ul>
      {/if}
      <p class="sign"><Logo size={18} />{m.app_name}</p>
    {/snippet}
  </Async>
</main>

<style>
  .more {
    position: relative;
    isolation: isolate;
    max-width: 480px;
    min-height: 100dvh;
    margin: 0 auto;
    padding: var(--au-top) 16px calc(var(--safe-bottom) + 112px);
  }
  .profile {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 16px 4px 0;
  }
  .ava {
    width: 56px;
    height: 56px;
    flex: none;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: var(--au-tint-2);
    color: var(--link-on-tone);
    font-size: 22px;
    font-weight: 600;
    object-fit: cover;
  }
  .who {
    min-width: 0;
  }
  .name {
    overflow: hidden;
    font-size: 22px;
    line-height: 1.2;
    font-weight: 600;
    letter-spacing: -0.025em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .s {
    margin-top: 2px;
    color: var(--hint);
    font-size: 14px;
  }
  .first {
    margin-top: 24px;
  }
  .second {
    margin-top: 16px;
  }
  .sign {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    margin-top: 28px;
    color: var(--hint);
    font-size: 13px;
  }
</style>
