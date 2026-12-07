// Подключение: какое приложение предложить. Выбранное абонентом, иначе первое с магазином для его устройства,
// иначе первое из списка (первое главное по настройке connect.apps).
import type { AppView } from '../../lib/types.gen'
import type { Platform } from '../platform'

export function pickApp(apps: AppView[], chosen: string, platform: Platform): AppView | undefined {
  return apps.find((a) => a.id === chosen) ?? apps.find((a) => a.stores[platform]) ?? apps[0]
}
