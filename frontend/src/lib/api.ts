// Тонкая обёртка над fetch: JSON, cookie сессии и понятные ошибки.

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

/** Сеть недоступна или сервер не ответил. */
export class NetworkError extends Error {
  constructor() {
    super('Нет связи с сервером')
  }
}

export interface RawResponse {
  status: number
  headers: Headers
  body: unknown
}

export async function request(method: string, path: string, body?: unknown, headers: Record<string, string> = {}): Promise<RawResponse> {
  let res: Response
  try {
    res = await fetch(path, {
      method,
      credentials: 'same-origin',
      headers: body === undefined ? headers : { 'Content-Type': 'application/json', ...headers },
      body: body === undefined ? undefined : JSON.stringify(body),
      // Свежесть данных обеспечивает синхронизация, HTTP-кеш браузера здесь не нужен.
      cache: 'no-store',
    })
  } catch {
    throw new NetworkError()
  }
  let data: unknown = null
  const text = res.status === 204 || res.status === 304 ? '' : await res.text()
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = null
    }
  }
  if (res.status >= 400) {
    const msg = (data as { error?: string } | null)?.error ?? `Ошибка ${res.status}`
    throw new ApiError(res.status, msg)
  }
  return { status: res.status, headers: res.headers, body: data }
}

export async function api<T = unknown>(method: string, path: string, body?: unknown): Promise<T> {
  return (await request(method, path, body)).body as T
}
