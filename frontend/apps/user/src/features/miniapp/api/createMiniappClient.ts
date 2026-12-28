import axios, { type AxiosInstance } from 'axios'

const TOKEN_KEY = 'auth_token'

// ミニアプリの API が返すエラー（{ error: { code, message } }）を、コードを落とさずに運ぶ。
// 本体共通の httpClient は AppError に変換してコードを捨てるため、ミニアプリ用は別にしている。
export class MiniappError extends Error {
  constructor(
    message: string,
    readonly code?: string,
    readonly status?: number,
  ) {
    super(message)
    this.name = 'MiniappError'
  }
}

export interface MiniappHttpClient {
  get(path: string, params?: Record<string, string>): Promise<unknown>
  post(path: string, body?: unknown): Promise<unknown>
  put(path: string, body?: unknown): Promise<unknown>
}

function toMiniappError(e: unknown): MiniappError {
  if (axios.isAxiosError(e)) {
    const detail = (e.response?.data as { error?: { code?: string; message?: string } } | undefined)?.error
    return new MiniappError(detail?.message ?? e.message, detail?.code, e.response?.status)
  }
  return new MiniappError(e instanceof Error ? e.message : String(e))
}

// ミニアプリ（/api/v1/miniapps/<id>）用の HTTP クライアント。認証（JWT）は本体の責務としてここで付ける。
export function createMiniappClient(miniappId: string, http: AxiosInstance = axios.create()): MiniappHttpClient {
  const request = async (config: Parameters<AxiosInstance['request']>[0]) => {
    const token = window.localStorage.getItem(TOKEN_KEY)
    try {
      const res = await http.request({
        baseURL: `/api/v1/miniapps/${miniappId}`,
        headers: token ? { Authorization: `Bearer ${token}` } : {},
        ...config,
      })
      return res.data as unknown
    } catch (e) {
      throw toMiniappError(e)
    }
  }

  return {
    get: (path, params) => request({ method: 'get', url: path, params }),
    post: (path, body) => request({ method: 'post', url: path, data: body }),
    put: (path, body) => request({ method: 'put', url: path, data: body }),
  }
}
