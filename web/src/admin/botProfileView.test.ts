import { describe, expect, it } from 'vitest'
import type { AdminBotProfile } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { changes, changesIn, draftOf, langHint, langTitle, previewCaption, overLimit, photoProblem, savedNote, shown } from './botProfileView'

const st = golden<AdminBotProfile>('admin_bot_profile')

describe('профиль бота', () => {
  it('языки по порядку сервера, у каждого своя подпись', () => {
    expect(st.langs.map((l) => langTitle(l.lang))).toEqual(['По умолчанию', 'Русский', 'English'])
    expect(st.langs.every((l) => langHint(l.lang) !== '')).toBe(true)
    expect(st.langs.map((l) => previewCaption(l.lang))).toEqual([
      'Так увидят в Telegram',
      'Так увидят в Telegram на русском',
      'Так увидят в Telegram на английском',
    ])
  })

  it('правки считаются по полям без пробелов по краям, как на сервере', () => {
    const draft = draftOf(st)
    expect(changes(st.langs, draft)).toBe(0)
    draft[1]!.name = '  Север  '
    expect(changes(st.langs, draft)).toBe(0)
    draft[1]!.name = 'Север плюс'
    draft[2]!.description = 'Subscription in one bot'
    expect(changes(st.langs, draft)).toBe(2)
    expect(changesIn(st.langs, draft, 'en')).toBe(1)
    expect(changesIn(st.langs, draft, '')).toBe(0)
    // Черновик отдельный: правка не трогает то, что пришло из Telegram.
    expect(st.langs[1]!.name).toBe('Север')
  })

  it('превью берёт текст своего языка, пустое поле показывает текст «По умолчанию»', () => {
    const draft = draftOf(st)
    expect(shown(draft, 'ru', 'name')).toBe('Север')
    expect(shown(draft, 'ru', 'short_description')).toBe('VPN без рекламы')
    expect(shown(draft, 'en', 'name')).toBe('Sever')
  })

  it('предел считается в знаках строки, смайлик за два', () => {
    expect(overLimit('я'.repeat(64), 64)).toBe(false)
    expect(overLimit('я'.repeat(65), 64)).toBe(true)
    expect(overLimit('\u{1F600}'.repeat(33), 64)).toBe(true)
    expect(overLimit(' я ', 1)).toBe(false)
  })

  it('итог сохранения словами', () => {
    expect(savedNote(0)).toBe('Без изменений: в Telegram всё так же')
    expect(savedNote(1)).toBe('Сохранено в Telegram: 1 поле')
    expect(savedNote(3)).toBe('Сохранено в Telegram: 3 поля')
    expect(savedNote(5)).toBe('Сохранено в Telegram: 5 полей')
  })

  it('аватар: JPG или PNG до предела сервера', () => {
    const max = st.photo_max_bytes
    expect(photoProblem({ type: 'image/jpeg', size: max }, max)).toBe('')
    expect(photoProblem({ type: 'image/png', size: 10 }, max)).toBe('')
    expect(photoProblem({ type: 'image/png', size: max + 1 }, max)).toBe('Файл тяжелее 5.0 МБ')
    expect(photoProblem({ type: 'image/gif', size: 10 }, max)).toBe('Нужен файл JPG или PNG')
  })
})
