import { describe, expect, it } from 'vitest'
import type { AdminReadKeyList, AdminTeam } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { keyView, memberView } from './teamView'

describe('команда и журнал на эталонах API', () => {
  it('владелец и помощник с правами', () => {
    const team = golden<AdminTeam>('admin_team').items.map(memberView)
    expect(team[0]).toMatchObject({ role: 'владелец', perms: 'все права', canRemove: false })
    const helper = team.find((m) => m.tg === 71)!
    expect(helper.role).toBe('помощник')
    expect(helper.perms).toBe('Абоненты: поиск и карточка, Сообщения абоненту')
    expect(helper.canRemove).toBe(true)
  })
})

describe('ключи для своих сервисов на эталоне API', () => {
  it('ключ с адресом, временем запроса и состоянием', () => {
    const [k] = golden<AdminReadKeyList>('admin_read_keys').items.map(keyView)
    expect(k).toMatchObject({ name: 'Север', ip: '198.51.100.7', state: 'работает', canOff: true })
    expect(k!.seen).not.toBe('не было')
    const off = keyView({ ...golden<AdminReadKeyList>('admin_read_keys').items[0]!, seen_at: null, disabled: true })
    expect(off).toMatchObject({ seen: 'не было', state: 'отключён', canOff: false })
  })
})
