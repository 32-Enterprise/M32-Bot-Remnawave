import type { AdminDevice, AdminUserCard } from '../lib/types.gen'
import { dt, gib, rub } from './format'
import { actionTitle, consentStatusTitle, consentWhyTitle, detailsText, label, langTitle, ledgerReason } from './labels'
import { longDay } from './overviewView'
import { payView } from './paymentsView'
import type { Tone } from './ui/Pill.svelte'
import type { IconName } from './ui/icons'
import { daysTo, initialOf, nameOf, relLong, shortDate, statusOf } from './usersView'

// Карточка абонента для панели справа: кто это, подписка, устройства, деньги и журнал подписями вместо кодов.

const two = (n: number) => String(n).padStart(2, '0')
const dayOf = (iso: string) => {
  const d = new Date(iso)
  return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}`
}

/** Телефон или компьютер по платформе из панели: значок строки устройства. */
export function deviceIcon(platform: string): IconName {
  return /win|mac|linux|desktop/i.test(platform) && !/ios|iphone|ipad|android/i.test(platform) ? 'laptop' : 'phone'
}

function deviceRow(d: AdminDevice) {
  const name = d.model.trim() || d.platform.trim() || d.hwid
  return { id: d.hwid, name, note: d.model.trim() ? d.platform : '', icon: deviceIcon(d.platform) }
}

// cardView это сводка карточки: подписка, лимиты, пометки.
export function cardView(c: AdminUserCard, now = new Date()) {
  const s = c.sub
  const title = nameOf(c)
  const left = s ? daysTo(s.expires_at, now) : null
  const st = statusOf(s ? (s.trial ? 'trial' : s.status) : 'none', c.banned, left)
  const live = c.consents.some((x) => x.status !== 'revoked')
  const plates: { text: string; tone: Tone | 'plain' }[] = [
    { text: st.text, tone: st.tone },
    ...(live ? [{ text: 'Автоплатёж', tone: 'plain' as const }] : []),
    ...(c.unreachable ? [{ text: 'Заблокировал бота', tone: 'warn' as const }] : []),
    { text: 'с ' + longDay(dayOf(c.created_at), true).replace(/^\d+ /, ''), tone: 'plain' },
  ]
  return {
    title,
    initial: initialOf(title, c.id),
    // Под именем: ник, если имя не ник, Telegram ID и почта.
    ids: [c.username && title !== '@' + c.username ? '@' + c.username : '', c.tg_id ? `ID ${c.tg_id}` : '', c.email].filter(Boolean),
    plates,
    balance: rub(c.balance),
    lang: label(langTitle, c.lang),
    // Откуда пришёл: кампания важнее приглашения, как в сводке.
    came: c.campaign_id ? `по ссылке «${c.campaign || 'кампания ' + c.campaign_id}»` : c.referrer_tg ? 'по приглашению' : 'сам, без ссылки',
    sub: s
      ? {
          tariff: s.trial ? 'пробный период' : s.tariff || 'без тарифа',
          until: longDay(dayOf(s.expires_at), true),
          short: shortDate(s.expires_at, now),
          left: relLong(left ?? 0),
          // Доля оставшегося срока для полосы: от длины оплаченного периода.
          share: s.period_days > 0 ? Math.min(1, Math.max(0, (left ?? 0) / s.period_days)) : 0,
          // Мягкий доступ после окончания: до какого числа абонент ещё на малом лимите.
          grace: s.grace_until ? dt(s.grace_until) : '',
          traffic: gib(s.traffic_bytes),
          devices: s.device_limit > 0 ? String(s.device_limit) : 'без лимита',
          autoRenew: s.auto_renew ? 'с баланса включено' : 'с баланса выключено',
          // Ждущая смена тарифа, докупленное и пометка «перенесён» из панели.
          queued: s.next_tariff ? `${s.next_tariff}, ${s.next_days} дн., ${rub(s.next_price)} уже списано` : '',
          extras: [
            s.extra_traffic_bytes > 0 ? `трафик +${gib(s.extra_traffic_bytes)} до ${dt(s.extra_traffic_until)}` : '',
            s.extra_devices > 0 ? `устройства +${s.extra_devices}` : '',
          ].filter(Boolean),
          imported: s.imported
            ? `перенесён из панели${s.own?.username ? ` (${s.own.username})` : ''}: ${gib(s.own?.traffic_bytes ?? 0)}, устройств ${s.own?.devices ? s.own.devices : 'без лимита'}`
            : '',
        }
      : null,
    devices: c.devices_ok ? c.devices.map(deviceRow) : null,
    devicesNote: c.devices_ok ? '' : 'Панель не ответила',
    // Журнал согласий на автоплатёж: что абонент видел, сколько и как закончилось.
    consents: c.consents.map((x) => ({
      id: x.id,
      title: `${label(consentStatusTitle, x.status)}${x.why ? ` (${label(consentWhyTitle, x.why)})` : ''}, ${x.gateway}, ${rub(x.amount)} за ${x.days} дн.`,
      terms: x.terms,
      when: `${dt(x.created_at)}${x.revoked_at ? `, отозвано ${dt(x.revoked_at)}` : ''}`,
    })),
    hasLiveConsent: live,
    // Деньги, платежи и журнал подписями: причина, касса и статус платежа, действие админа.
    ledger: c.ledger.map((e, i) => ({
      id: i,
      when: dt(e.created_at),
      amount: rub(e.amount),
      minus: e.amount < 0,
      reason: label(ledgerReason, e.reason),
      comment: e.comment,
    })),
    // Кнопки «Подтвердить» и «Вернуть» по can_confirm и can_refund от сервера (payView).
    payments: c.payments.map(payView),
    audit: c.audit.map((a) => ({
      id: a.id,
      when: shortDate(a.at, now),
      admin: String(a.admin_tg),
      action: actionTitle(a.action),
      details: detailsText(a.details),
    })),
  }
}

export type CardView = ReturnType<typeof cardView>
