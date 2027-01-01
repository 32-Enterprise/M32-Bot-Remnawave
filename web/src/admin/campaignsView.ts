import type { AdminCampaign, AdminCampaignReport, AdminRefLeader } from '../lib/types.gen'
import { dt, rub } from './format'
import { place } from './menu'
import type { Figure } from './ui/Figures.svelte'
import { initialOf, nameOf } from './usersView'

export interface CampaignForm {
  code: string
  name: string
  percent: string
}

export const emptyCampaign = (): CampaignForm => ({ code: '', name: '', percent: '0' })

// formToCampaign собирает тело запроса или говорит, что не так. Сервер проверит всё ещё раз.
export function formToCampaign(f: CampaignForm): { ok: { code: string; name: string; partner_percent: number } } | { error: string } {
  const code = f.code.trim()
  const percent = /^\d{1,3}$/.test(f.percent.trim()) ? Number(f.percent) : -1
  if (!/^[A-Za-z0-9]{1,32}$/.test(code)) return { error: 'Код: латиница и цифры, до 32 знаков' }
  if (!f.name.trim() || [...f.name.trim()].length > 60) return { error: 'Название: от 1 до 60 знаков' }
  if (percent < 0 || percent > 100) return { error: 'Доля партнёра: целое число от 0 до 100' }
  return { ok: { code, name: f.name.trim(), partner_percent: percent } }
}

export function campaignView(c: AdminCampaign) {
  return {
    id: c.id,
    code: c.code,
    name: c.name,
    percent: `${c.partner_percent} %`,
    created: dt(c.created_at),
    active: c.active,
    link: c.link,
  }
}

// reportView это отчёт для экрана. Доля партнёра расчётная: выручка за вычетом возвратов на процент.
export function reportView(r: AdminCampaignReport) {
  return {
    title: `${r.campaign.name}, ${r.from} по ${r.to}`,
    stats: [
      { label: 'Запуски', value: String(r.hits) },
      { label: 'Новые', value: String(r.new_users) },
      { label: 'Пробные', value: String(r.trials) },
      { label: 'Оплаты', value: String(r.payments) },
      { label: 'Выручка', value: rub(r.revenue) },
      { label: `Доля партнёра ${r.campaign.partner_percent} %`, value: rub(r.partner_share) },
    ] satisfies Figure[],
  }
}

// refLeaderView это строка «Кто сколько привёл»: абонент ником, Telegram ID или почтой со ссылкой на карточку,
// сколько пришло и купили, сколько денег и дней подписки ему начислено.
export function refLeaderView(r: AdminRefLeader) {
  const name = nameOf({ id: r.user_id, username: r.username, tg_id: r.tg_id, email: r.email })
  return {
    id: r.user_id,
    name,
    initial: initialOf(name, r.user_id),
    href: place('users', String(r.user_id)),
    invited: String(r.invited),
    bought: String(r.bought),
    earned: rub(r.earned),
    days: String(r.days),
  }
}
