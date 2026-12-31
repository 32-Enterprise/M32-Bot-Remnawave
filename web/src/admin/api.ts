import type { ErrorBody } from '../lib/types.gen'

// Ошибка ответа API: статус, код и текст с сервера, поясняющее detail (какой тег не разрешён и т.п.).
export class ApiError extends Error {
  constructor(
    public status: number,
    public body: ErrorBody,
  ) {
    super(body.text || body.code)
  }
  get detail(): string {
    return this.body.detail ?? ''
  }
}

export type Fetch = typeof fetch

// Клиент API админки. Изменяющие запросы несут X-Worker и JSON, как требует сервер; cookie ставит браузер сам.
export function client(f: Fetch = (...a) => fetch(...a)) {
  return async function api<T>(method: string, path: string, body?: unknown): Promise<T> {
    const init: RequestInit = { method, credentials: 'same-origin', headers: {} }
    if (method !== 'GET') {
      init.headers = { 'X-Worker': '1', 'Content-Type': 'application/json' }
      init.body = JSON.stringify(body ?? {})
    }
    return parse<T>(await f('/api/admin' + path, init))
  }
}

// uploader шлёт файл как есть, без JSON: application/octet-stream (или свой тип) и X-Worker, длину ставит браузер.
// Так принимают файлы адреса переезда и архив своего дизайна (application/zip), файл не раздувается в base64.
export function uploader(f: Fetch = (...a) => fetch(...a)) {
  return async function upload<T>(path: string, file: Blob, type = 'application/octet-stream'): Promise<T> {
    const headers = { 'X-Worker': '1', 'Content-Type': type }
    return parse<T>(await f('/api/admin' + path, { method: 'POST', credentials: 'same-origin', headers, body: file }))
  }
}

async function parse<T>(res: Response): Promise<T> {
  const text = await res.text()
  let data: unknown = {}
  let broken = false
  try {
    if (text) data = JSON.parse(text)
  } catch {
    broken = true
  }
  if (!res.ok) {
    // Worker отказывает всегда с кодом. Без кода ответил прокси перед ним: Worker перезапускается или не успел.
    const body = data as ErrorBody | null
    throw new ApiError(res.status, body?.code ? body : { code: '', text: `Сервер не ответил, код ${res.status}` })
  }
  if (broken) throw new ApiError(res.status, { code: '', text: 'Ответ сервера не разобран' })
  return data as T
}

export type Api = ReturnType<typeof client>
export const api: Api = client()
export const upload = uploader()

// qs собирает строку запроса без пустых значений.
export function qs(params: Record<string, string | number | undefined>): string {
  const p = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '' && v !== 0) p.set(k, String(v))
  }
  const s = p.toString()
  return s ? '?' + s : ''
}

// errText это текст ошибки для экрана: что сказал сервер и пояснение.
export function errText(e: unknown): string {
  if (e instanceof ApiError) return e.detail ? `${e.message}: ${e.detail}` : e.message
  return 'Не получилось связаться с сервером'
}
