export const DEFAULT_BASE_URL = 'https://api.quanttide.com/qtcloud-code'

const CONFIG_KEY = 'qtcloud-code-lite.connection'

export type ConnectionConfig = {
  baseUrl: string
  token: string
}

export type Codebase = {
  id: string
  name: string
  title: string
  description: string
  target: string
  created_at: string
  updated_at: string
}

export type Deliverable = {
  id: string
  codebase: string
  title: string
  summary: string
  base: string
  target: string
  status: string
  created_at: string
  updated_at: string
}

export type DeliverableFile = {
  name: string
  size: number
  etag: string
  updated_at: string
}

export class ApiError extends Error {
  status: number
  code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

function storage(): Storage | null {
  if (typeof window === 'undefined') return null
  try {
    return window.localStorage
  } catch {
    return null
  }
}

export function normalizeBaseUrl(baseUrl: string): string {
  const trimmed = baseUrl.trim() || DEFAULT_BASE_URL
  return trimmed.replace(/\/+$/, '')
}

export function loadConfig(): ConnectionConfig {
  const store = storage()
  if (store) {
    try {
      const raw = store.getItem(CONFIG_KEY)
      if (raw) {
        const parsed = JSON.parse(raw) as Partial<ConnectionConfig>
        return {
          baseUrl: normalizeBaseUrl(parsed.baseUrl ?? DEFAULT_BASE_URL),
          token: parsed.token ?? '',
        }
      }
    } catch {
      // 配置损坏时回默认值
    }
  }
  return { baseUrl: DEFAULT_BASE_URL, token: '' }
}

export function saveConfig(config: ConnectionConfig): void {
  const next = {
    baseUrl: normalizeBaseUrl(config.baseUrl),
    token: config.token.trim(),
  }
  const store = storage()
  if (store) {
    try {
      store.setItem(CONFIG_KEY, JSON.stringify(next))
    } catch {
      // 无本地存储时忽略；本次会话仍可使用当前表单值
    }
  }
}

function apiUrl(config: ConnectionConfig, path: string): string {
  return `${normalizeBaseUrl(config.baseUrl)}${path}`
}

function headersOf(config: ConnectionConfig, accept = 'application/json'): Record<string, string> {
  const headers: Record<string, string> = { Accept: accept }
  if (config.token) headers['X-Qtcloud-Code-Token'] = config.token
  return headers
}

async function responseError(response: Response): Promise<ApiError> {
  let code = ''
  let message = ''
  try {
    const raw = await response.text()
    if (raw) {
      try {
        const parsed = JSON.parse(raw) as { error?: { code?: string; message?: string } }
        code = parsed.error?.code ?? ''
        message = parsed.error?.message ?? ''
      } catch {
        message = raw
      }
    }
  } catch {
    // 忽略读取失败
  }
  if (!message) message = response.statusText || `请求失败（${response.status}）`
  return new ApiError(response.status, code || 'request_failed', message)
}

async function requestJson<T>(config: ConnectionConfig, path: string, init?: RequestInit): Promise<T> {
  let response: Response
  try {
    response = await fetch(apiUrl(config, path), {
      ...init,
      headers: { ...headersOf(config), ...(init?.headers ?? {}) },
    })
  } catch {
    throw new ApiError(0, 'network_error', '无法连接服务，请检查服务地址与网络')
  }
  if (!response.ok) throw await responseError(response)
  return (await response.json()) as T
}

export function listCodebases(config: ConnectionConfig): Promise<Codebase[]> {
  return requestJson<{ codebases: Codebase[] }>(config, '/codebases').then((data) => data.codebases ?? [])
}

export function listDeliverables(config: ConnectionConfig, codebase: string): Promise<Deliverable[]> {
  return requestJson<{ deliverables: Deliverable[] }>(
    config,
    `/codebases/${encodeURIComponent(codebase)}/deliverables`,
  ).then((data) => data.deliverables ?? [])
}

export function listFiles(
  config: ConnectionConfig,
  codebase: string,
  deliverable: string,
): Promise<DeliverableFile[]> {
  return requestJson<{ files: DeliverableFile[] }>(
    config,
    `/codebases/${encodeURIComponent(codebase)}/deliverables/${encodeURIComponent(deliverable)}/files`,
  ).then((data) => data.files ?? [])
}

export async function fetchFileText(
  config: ConnectionConfig,
  codebase: string,
  deliverable: string,
  path: string,
): Promise<string> {
  let response: Response
  try {
    const encodedPath = path
      .split('/')
      .map((segment) => encodeURIComponent(segment))
      .join('/')
    response = await fetch(
      apiUrl(
        config,
        `/codebases/${encodeURIComponent(codebase)}/deliverables/${encodeURIComponent(deliverable)}/files/${encodedPath}`,
      ),
      { headers: headersOf(config, 'text/html, text/plain;q=0.9, */*;q=0.8') },
    )
  } catch {
    throw new ApiError(0, 'network_error', '无法连接服务，请检查服务地址与网络')
  }
  if (!response.ok) throw await responseError(response)
  return response.text()
}
