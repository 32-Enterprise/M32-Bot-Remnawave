<script lang="ts">
  import { tick } from 'svelte'
  import type { AdminSettingList, AdminSettingResult, AdminTariffList, PaletteView } from '../lib/types.gen'
  import { api, errText } from './api'
  import AppIcon from './AppIcon.svelte'
  import AppName from './AppName.svelte'
  import AppPhoto from './AppPhoto.svelte'
  import BrandColor from './BrandColor.svelte'
  import BrandNav from './BrandNav.svelte'
  import BrandProfile from './BrandProfile.svelte'
  import BrandScreens from './BrandScreens.svelte'
  import { settingNote } from './configView'
  import CustomDesign from './CustomDesign.svelte'
  import type { PreviewTarget } from './customView'
  import { can, place } from './menu'
  import { appState, modeProblem, readiness, type AdminStyle, type AppState, type Problem } from './miniappView'
  import MiniMode from './MiniMode.svelte'
  import MiniStage from './MiniStage.svelte'
  import { session } from './session.svelte'
  import StylePick from './StylePick.svelte'
  import { trackPending } from './ui/confirms.svelte'
  import Line from './ui/Line.svelte'
  import Note from './ui/Note.svelte'
  import Toggle from './ui/Toggle.svelte'

  // «Бренд»: как бот и Mini App выглядят у абонента, на одном экране. Разделы сверху вниз: режим, название
  // и иконка, цвет, вид Mini App, профиль бота, картинки экранов бота; справа один телефон по несохранённым правкам:
  // название, вид и черновик цвета (его видит только телефон, админка перекрашивается после «Сохранить цвет»). Каждая
  // настройка сохраняется прежним способом: режим через ядро, строки через /settings/set, цвет через set_many, с «Да»,
  // где его ждёт ядро.
  const PARTS = [
    { id: 'brand-mode', title: 'Режим', nav: 'Режим' },
    { id: 'brand-name', title: 'Название и иконка', nav: 'Название' },
    { id: 'brand-color', title: 'Цвет', nav: 'Цвет' },
    { id: 'brand-look', title: 'Вид Mini App', nav: 'Вид' },
    { id: 'brand-profile', title: 'Профиль бота', nav: 'Профиль' },
    { id: 'brand-cards', title: 'Картинки экранов бота', nav: 'Картинки' },
  ]
  type Part = 'brand-mode' | 'brand-look'

  let st = $state<AppState | null>(null)
  let on = $state(false)
  let menu = $state(false)
  let fullscreen = $state(true)
  let name = $state('')
  let saved = $state<AdminStyle>('card')
  let picked = $state<AdminStyle>('card')
  let target = $state<PreviewTarget | null>(null)
  let draft = $state<PaletteView | null>(null)
  let error = $state('')
  let modeErr = $state<Problem | null>(null)
  let modeNote = $state('')
  let said = $state<{ at: Part; text: string; ok: boolean } | null>(null) // ответ последнего переключателя у его раздела
  let busy = $state(false)
  let icon = $state(0)
  let photo = $state(0)
  let shots = $state(0) // картинки экранов встали: строка фото «Открыть» перечитывает своё фото
  let customIcon = $state<boolean | null>(null)
  let tariffs = $state<number | null>(null)
  let stage = $state<HTMLElement | null>(null)
  let shown = $state(false) // телефон на узком экране

  const canSave = $derived(!!session.me && can(session.me, 'owner')) // /settings/set только владельцу
  const checks = $derived(st ? readiness(st.name, session.me?.name_fallback ?? '', customIcon, tariffs) : [])

  async function load() {
    try {
      const s = appState((await api<AdminSettingList>('GET', '/settings')).items)
      st = s
      on = s.on
      menu = s.menu
      fullscreen = s.fullscreen
      name = s.name
      saved = picked = s.style
    } catch (e) {
      error = errText(e)
    }
    // Готовность: без ответа проверки просто нет, экран работает.
    api<AdminTariffList>('GET', '/tariffs').then((r) => (tariffs = r.tariffs.filter((t) => t.active && t.periods.length > 0).length), () => {})
  }

  async function switchMode() {
    if (!st) return
    const next = !on
    modeErr = null
    modeNote = ''
    busy = true
    try {
      const res = await api<Partial<AdminSettingResult>>('POST', '/miniapp/mode', { on: next })
      if (trackPending(res)) {
        modeNote = 'Подтвердите в Telegram: до «Да» бот работает как раньше'
        return
      }
      st.on = on = next
      modeNote = next ? 'Готово: бот открывает Mini App, кнопка меню появится в течение 15 секунд' : 'Готово: бот снова отвечает кнопками'
      await reloadMenu()
    } catch (e) {
      modeErr = modeProblem(e)
    } finally {
      busy = false
    }
  }

  // Кнопку меню выбирает ядро, и в режиме Mini App оно её держит: после смены режима её состояние перечитывается
  // с сервера. Без ответа остаётся прежнее, его поправит перезагрузка экрана.
  async function reloadMenu() {
    const list = await api<AdminSettingList>('GET', '/settings').catch(() => null)
    if (!list || !st) return
    const s = appState(list.items)
    st.menu = menu = s.menu
    st.menuLocked = s.menuLocked
  }

  async function setFlag(key: 'app.miniapp' | 'app.fullscreen', value: boolean) {
    if (!st) return
    const at = key === 'app.miniapp' ? 'brand-mode' : 'brand-look'
    said = null
    try {
      const res = await api<AdminSettingResult>('POST', '/settings/set', { key, value: String(value) })
      trackPending(res)
      said = { at, text: settingNote(res), ok: true }
      if (key === 'app.miniapp') st.menu = value
      else st.fullscreen = value
    } catch (e) {
      said = { at, text: errText(e), ok: false }
      menu = st.menu
      fullscreen = st.fullscreen
    }
  }

  // На узком экране телефон спрятан под кнопкой: «Как увидит абонент» у вида открывает его и ведёт к нему.
  async function showPhone() {
    shown = true
    await tick()
    stage?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  $effect(() => {
    void load()
  })
</script>

{#snippet answer(at: Part)}
  {#if said?.at === at}<p class="msg" class:ok={said.ok} class:err={!said.ok} role={said.ok ? 'status' : 'alert'}>{said.text}</p>{/if}
{/snippet}

{#if error}<Note tone="danger">{error}</Note>{/if}

{#if st}
  <div class="brand">
    <div class="cfg">
      <BrandNav parts={PARTS} />

      <section id="brand-mode" class="part" aria-labelledby="brand-mode-h">
        <h2 id="brand-mode-h">{PARTS[0]!.title}</h2>
        <MiniMode {on} {busy} {checks} problem={modeErr} note={modeNote} onswitch={switchMode} />
        <div class="rows">
          <div class="flag">
            <Toggle
              bind:checked={menu}
              disabled={st.menuLocked}
              label="Кнопка меню бота открывает Mini App"
              hint={st.menuLocked
                ? 'В режиме Mini App кнопка меню всегда открывает Mini App'
                : 'Выключено: кнопка меню показывает список команд. Меняется в боте в течение 15 секунд'}
              onchange={(v) => setFlag('app.miniapp', v)}
            />
          </div>
        </div>
        {@render answer('brand-mode')}
      </section>

      <section id="brand-name" class="part" aria-labelledby="brand-name-h">
        <h2 id="brand-name-h">{PARTS[1]!.title}</h2>
        <div class="rows">
          <AppName bind:name bind:saved={st.name} />
          <AppIcon bind:version={icon} bind:custom={customIcon} />
        </div>
      </section>

      <section id="brand-color" class="part" aria-labelledby="brand-color-h">
        <h2 id="brand-color-h">{PARTS[2]!.title}</h2>
        <BrandColor bind:preview={draft} />
      </section>

      <section id="brand-look" class="part" aria-labelledby="brand-look-h">
        <h2 id="brand-look-h">{PARTS[3]!.title}</h2>
        <div class="rows">
          <StylePick bind:saved bind:picked {canSave} onpreview={showPhone} />
          {#if picked === 'custom'}<CustomDesign bind:design={st.design} bind:target {canSave} />{/if}
          {#key shots}<AppPhoto bind:version={photo} />{/key}
          <div class="flag">
            <Toggle
              bind:checked={fullscreen}
              label="На весь экран"
              hint={st.hints['app.fullscreen'] ?? 'На телефоне с Telegram 8.0 и новее'}
              onchange={(v) => setFlag('app.fullscreen', v)}
            />
          </div>
          <Line label="Разделы кабинета" hint="Друзья, промокоды, баланс и другие" href={place('design')}>
            {st.features.on} из {st.features.all} включены
          </Line>
        </div>
        {@render answer('brand-look')}
      </section>

      <section id="brand-profile" class="part" aria-labelledby="brand-profile-h">
        <h2 id="brand-profile-h">{PARTS[4]!.title}</h2>
        <BrandProfile />
      </section>

      <section id="brand-cards" class="part" aria-labelledby="brand-cards-h">
        <h2 id="brand-cards-h">{PARTS[5]!.title}</h2>
        <BrandScreens
          {name}
          palette={draft}
          onput={() => {
            photo++
            shots++
          }}
        />
      </section>
    </div>

    <aside class="stage" class:tall={picked === 'custom'} aria-label="Как увидит абонент" bind:this={stage}>
      <button type="button" class="show" aria-expanded={shown} onclick={() => (shown = !shown)}>{shown ? 'Скрыть превью' : 'Показать превью'}</button>
      <div class="phone-box" class:open={shown}>
        <MiniStage {on} {menu} {name} style={picked} design={target} {icon} {photo} palette={draft} />
      </div>
    </aside>
  </div>
{/if}

<style>
  /* Настройки слева, телефон справа без своей подложки и на виду при прокрутке настроек. До 1180 точек телефон
     над настройками и спрятан под кнопкой «Показать превью». */
  .brand {
    display: grid;
    grid-template-columns: minmax(0, 728px) 400px;
    gap: 48px;
    align-items: start;
  }
  .cfg {
    min-width: 0;
  }
  .part {
    margin-top: 36px;
    scroll-margin-top: 64px;
  }
  .part:first-of-type {
    margin-top: 8px;
  }
  .part h2 {
    margin: 0 0 12px;
    font-size: 15px;
    font-weight: 600;
  }
  .rows {
    margin-top: 10px;
    border-top: 1px solid var(--rule-2);
  }
  .part h2 + .rows {
    margin-top: 0;
  }
  .flag {
    padding: 4px 0;
    border-bottom: 1px solid var(--rule-2);
  }
  .msg {
    margin: 8px 0 0;
    font-size: 12px;
  }
  .stage {
    position: sticky;
    top: 24px;
    scroll-margin-top: 16px;
  }
  /* Превью своего дизайна с журналом выше окна: колонка листается со страницей. */
  .stage.tall {
    position: static;
  }
  .show {
    display: none;
  }
  @media (max-width: 1180px) {
    .brand {
      grid-template-columns: minmax(0, 1fr);
      gap: 16px;
    }
    .stage {
      position: static;
      order: -1;
    }
    .show {
      display: inline-flex;
    }
    .phone-box {
      display: none;
    }
    .phone-box.open {
      display: block;
      padding-top: 20px;
    }
  }
  @media (max-width: 900px) {
    .part {
      scroll-margin-top: 120px;
    }
    .stage {
      scroll-margin-top: 72px;
    }
  }
</style>
