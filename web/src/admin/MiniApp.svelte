<script lang="ts">
  import type { StyleName } from '../app/styles/names'
  import type { AdminSettingList, AdminSettingResult, AdminTariffList } from '../lib/types.gen'
  import { api, errText } from './api'
  import AppIcon from './AppIcon.svelte'
  import AppPhoto from './AppPhoto.svelte'
  import { settingNote } from './configView'
  import { can, place } from './menu'
  import { appState, modeProblem, readiness, type AppState, type Problem } from './miniappView'
  import MiniMode from './MiniMode.svelte'
  import MiniStage from './MiniStage.svelte'
  import { paletteTitle } from './paletteView'
  import { session } from './session.svelte'
  import StylePick from './StylePick.svelte'
  import { trackPending } from './ui/confirms.svelte'
  import Line from './ui/Line.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Toggle from './ui/Toggle.svelte'

  // Раздел «Mini App»: режим бота одной кнопкой (ядро включает раздел, кнопку меню и режим вместе), что изменится
  // и готовность; ниже название и вид строками; справа телефон по несохранённым правкам.
  let st = $state<AppState | null>(null)
  let on = $state(false)
  let menu = $state(false)
  let fullscreen = $state(true)
  let name = $state('')
  let saved = $state<StyleName>('card')
  let picked = $state<StyleName>('card')
  let error = $state('')
  let modeErr = $state<Problem | null>(null)
  let modeNote = $state('')
  let note = $state('')
  let nameErr = $state('')
  let busy = $state(false)
  let icon = $state(0)
  let photo = $state(0)
  let customIcon = $state<boolean | null>(null)
  let tariffs = $state<number | null>(null)
  let stage = $state<HTMLElement | null>(null)

  const canSave = $derived(!!session.me && can(session.me, 'owner')) // /settings/set только владельцу
  const checks = $derived(st ? readiness(st.name, customIcon, tariffs) : [])
  const palette = $derived(session.me ? paletteTitle(session.me.palette.name) : '')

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
    // Готовность: без ответа проверки просто нет, раздел работает.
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
      if (next) st.menu = menu = true
      modeNote = next ? 'Готово: бот открывает Mini App, кнопка меню появится в течение 15 секунд' : 'Готово: бот снова отвечает кнопками'
    } catch (e) {
      modeErr = modeProblem(e)
    } finally {
      busy = false
    }
  }

  async function set(key: string, value: string): Promise<string> {
    const res = await api<AdminSettingResult>('POST', '/settings/set', { key, value })
    trackPending(res)
    return settingNote(res)
  }

  async function setFlag(key: 'app.miniapp' | 'app.fullscreen', value: boolean) {
    if (!st) return
    note = ''
    error = ''
    try {
      note = await set(key, String(value))
      if (key === 'app.miniapp') st.menu = value
      else st.fullscreen = value
    } catch (e) {
      error = errText(e)
      menu = st.menu
      fullscreen = st.fullscreen
    }
  }

  async function saveName(ev: SubmitEvent) {
    ev.preventDefault()
    if (!st) return
    nameErr = ''
    note = ''
    busy = true
    try {
      note = await set('app.name', name.trim())
      st.name = name.trim()
    } catch (e) {
      nameErr = errText(e)
    } finally {
      busy = false
    }
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Mini App" note="Кабинет прямо в Telegram: подписка, оплата, устройства и друзья на одном экране." />

{#if error}<Note tone="danger">{error}</Note>{/if}

{#if st}
  <div class="wrap">
    <div class="cfg">
      <MiniMode {on} {busy} {checks} problem={modeErr} note={modeNote} onswitch={switchMode} />

      <h2 class="h">Название и вид</h2>
      <div class="rows">
        <form onsubmit={saveName}>
          <Line label="Название" hint="В шапке, на кнопке «Открыть» и под иконкой, до 45 знаков" id="app-name">
            <span class="inp"><input id="app-name" maxlength="45" autocomplete="off" bind:value={name} /><span class="cnt">{name.length} / 45</span></span>
            <button class="primary" disabled={busy || name.trim() === st.name}>Сохранить</button>
          </Line>
        </form>
        {#if nameErr}<p class="msg err">{nameErr}</p>{/if}
        <StylePick bind:saved bind:picked {canSave} onpreview={() => stage?.scrollIntoView({ behavior: 'smooth', block: 'start' })} />
        <AppIcon bind:version={icon} bind:custom={customIcon} />
        <AppPhoto bind:version={photo} />
        <div class="flag">
          <Toggle
            bind:checked={fullscreen}
            label="На весь экран"
            hint={st.hints['app.fullscreen'] ?? 'На телефоне с Telegram 8.0 и новее'}
            onchange={(v) => setFlag('app.fullscreen', v)}
          />
        </div>
        <div class="flag">
          <Toggle
            bind:checked={menu}
            label="Кнопка меню бота открывает Mini App"
            hint="Выключено: кнопка меню показывает список команд. Меняется в боте в течение 15 секунд"
            onchange={(v) => setFlag('app.miniapp', v)}
          />
        </div>
        <Line label="Цвет бренда" hint="Общий для Mini App, кабинета и админки" href={place('palette')}>
          <span class="sw" aria-hidden="true"></span>{palette}
        </Line>
        <Line label="Разделы кабинета" hint="Друзья, промокоды, баланс и другие" href={place('design')}>
          {st.features.on} из {st.features.all} включены
        </Line>
      </div>
      {#if note}<p class="msg ok" role="status">{note}</p>{/if}
    </div>

    <aside class="stage" aria-label="Как увидит абонент" bind:this={stage}>
      <MiniStage {on} {menu} {name} style={picked} {icon} {photo} />
    </aside>
  </div>
{/if}

<style>
  /* Лист без полей: настройки слева, колонка с телефоном справа во всю высоту листа. Сверху поле листа 28
     и отступ пустой на компьютере шапки экрана 20. */
  .wrap {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 460px;
    min-height: calc(100vh - 70px);
    margin: -48px -32px -48px;
  }
  .cfg {
    max-width: 728px;
    padding: 48px 48px 48px;
  }
  .stage {
    padding: 28px 0 32px;
    border-left: 1px solid var(--rule-2);
    background: var(--bg);
    scroll-margin-top: 56px;
  }
  .h {
    margin: 36px 0 4px;
    font-size: 14px;
    font-weight: 600;
  }
  .rows {
    margin-top: 10px;
    border-top: 1px solid var(--rule-2);
  }
  .flag {
    padding: 4px 0;
    border-bottom: 1px solid var(--rule-2);
  }
  .inp {
    position: relative;
    flex: 1;
    max-width: 300px;
  }
  .inp input {
    width: 100%;
    padding-right: 64px;
  }
  .cnt {
    position: absolute;
    top: 50%;
    right: 10px;
    color: var(--ink-3);
    font: 400 12px var(--code);
    transform: translateY(-50%);
  }
  .sw {
    width: 16px;
    height: 16px;
    border-radius: 5px;
    background: var(--accent);
  }
  .msg {
    margin: 8px 0 0;
    font-size: 12px;
  }
  @media (max-width: 1180px) {
    .wrap {
      grid-template-columns: minmax(0, 1fr);
    }
    .stage {
      border-top: 1px solid var(--rule-2);
      border-left: 0;
    }
  }
  @media (max-width: 760px) {
    .wrap {
      min-height: 0;
      margin: 0 -16px -112px;
    }
    .cfg {
      padding: 0 16px 32px;
    }
    .stage {
      padding: 24px 0 112px;
    }
    .inp {
      max-width: none;
    }
  }
</style>
