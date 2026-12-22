const BASE = '/api/v1/admin'
const OFFLINE = 'Não foi possível falar com o servidor. Verifique se a API está no ar.'

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export async function api<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  let response: Response
  try {
    response = await fetch(`${BASE}${path}`, {
      method,
      credentials: 'include',
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, OFFLINE)
  }
  if (response.status === 204) return undefined as T

  const payload = (await response.json().catch(() => null)) as {
    data?: T
    error?: { message: string }
  } | null
  if (!response.ok || !payload) {
    throw new ApiError(response.status, payload?.error?.message ?? OFFLINE)
  }
  return payload.data as T
}
