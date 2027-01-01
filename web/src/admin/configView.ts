import type { AdminGateway, AdminSetting, AdminSettingResult, AdminText } from '../lib/types.gen'
import { dt, parseRub } from './format'
import { appliesNote } from './ui/saved'

// Настройки, где значение это сквады панели: их выбирают галочками (SquadPick).
const SQUAD_KEYS = ['trial.squads', 'grace.squads']

// settingView это настройка для экрана. У секрета поле ввода пустое, а маска идёт подсказкой.
export function settingView(s: AdminSetting) {
  return {
    key: s.key,
    desc: s.desc,
    group: s.group,
    kind: s.kind,
    input: s.secret ? '' : s.value,
    placeholder: s.secret ? (s.value ? `сейчас ${s.value}` : 'не задан') : '',
    inputType: s.secret ? 'password' : s.kind === 'int' || s.kind === 'money' ? 'number' : 'text',
    isBool: s.kind === 'bool',
    changed: s.changed,
    def: s.secret ? '' : s.default,
    needsYes: s.confirm,
    secret: s.secret,
    ...settingLabel(s.desc, s.kind === 'money'),
    isMoney: s.kind === 'money',
    restart: s.restart,
    screen: s.screen,
    choices: s.choices ?? [],
    isSquads: SQUAD_KEYS.includes(s.key),
  }
}

export type SettingView = ReturnType<typeof settingView>

// settingLabel делит описание настройки на подпись строки (первое предложение) и пояснение (остальное).
// У денежной настройки из описания убираются «в копейках», «копейки», «копеек»: на экране сумма в рублях.
export function settingLabel(desc: string, money = false): { label: string; hint: string } {
  let d = desc.trim()
  if (money) d = d.replace(/,?\s*(в\s+)?копе(йк(ах|и|а)|ек)(?![а-яё])/gi, '').replace(/\s+([,.:])/g, '$1')
  const m = /^(.+?[^.\s])\.\s+(.+)$/s.exec(d)
  const label = (m ? m[1]! : d.replace(/\.$/, '')).trim()
  return { label: label.charAt(0).toUpperCase() + label.slice(1), hint: m ? m[2]!.trim() : '' }
}

// settingInput это значение для записи из поля экрана: флаг true или false, деньги копейками из суммы в рублях.
// null значит, что ввод не разобран и записывать нечего.
export function settingInput(s: { isMoney: boolean; isBool: boolean }, value: string | number | boolean | null): string | null {
  if (s.isBool) return value === true || value === 'true' ? 'true' : 'false'
  if (value === null) return null
  if (s.isMoney) {
    const kop = typeof value === 'number' ? value : parseRub(String(value))
    return kop === null ? null : String(kop)
  }
  return String(value)
}

// settingNote говорит, что произошло после правки: применилось, применится после перезапуска или ждёт «Да».
// Срок «Да» здесь не пишется: его показывает плашка в шапке по ответу сервера.
export function settingNote(res: AdminSettingResult, restart = false): string {
  if (res.pending) return 'Подтвердите в Telegram: до «Да» действует старое значение'
  return appliesNote(restart)
}

export function textView(t: AdminText) {
  return {
    key: t.key,
    params: t.params.map((p) => `{${p}}`),
    ru: t.ru,
    en: t.en,
    changedRu: t.changed_ru,
    changedEn: t.changed_en,
    defaultRu: t.default_ru,
    defaultEn: t.default_en,
    limit: textLimit(t.key),
  }
}

// textLimit это предел длины текста, как в ядре: подпись кнопки до 64 знаков, заголовок и описание счёта звёздами
// по пределам Telegram, сообщение до 4096.
function textLimit(key: string): number {
  if (['stars.title', 'stars.sub_title', 'app.stars_title'].includes(key)) return 32
  if (['stars.desc', 'stars.sub_desc', 'app.stars_desc'].includes(key)) return 255
  return key.startsWith('btn.') ? 64 : 4096
}

export function gatewayView(g: AdminGateway) {
  return {
    name: g.name,
    title: g.title,
    state: g.enabled ? (g.configured ? 'Включена' : 'Включена, но ключей нет') : 'Выключена',
    keys: g.configured ? 'Ключи заполнены' : 'Ключи не заполнены',
    canEnable: g.configured,
    paid: !!g.last_paid_at,
    lastPaid: g.last_paid_at ? dt(g.last_paid_at) : 'оплат не было',
    pending: g.pending,
    enabled: g.enabled,
    settings: g.settings.map(settingView),
  }
}
