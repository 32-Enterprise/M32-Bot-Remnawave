import { describe, expect, it } from 'vitest'
import type { AdminTeam } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { memberView } from './teamView'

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
