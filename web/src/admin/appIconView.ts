import type { AdminAppIcon } from '../lib/types.gen'

// Предел файла иконки: сервер проверяет то же самое, здесь отказ приходит до отправки.
export const maxIconBytes = 64 * 1024

export function iconStatus(st: AdminAppIcon): string {
  return st.custom ? 'Загружена своя иконка' : 'Иконка по умолчанию'
}

// iconProblem говорит, чем файл не подходит, или пусто, если подходит.
export function iconProblem(file: { type: string; size: number }): string {
  if (file.type !== 'image/png') return 'Нужен файл PNG'
  if (file.size > maxIconBytes) return 'Файл тяжелее 64 КБ'
  return ''
}

// toBase64 переводит байты файла в base64 для запроса.
export function toBase64(bytes: Uint8Array): string {
  let s = ''
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}
