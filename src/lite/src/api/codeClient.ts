export const DEFAULT_BASE_URL = 'https://api.quanttide.com/qtcloud-code'

const CONFIG_KEY = 'qtcloud-code-lite.connection'

export type ConnectionConfig = {
  baseUrl: string
  token: string // 身份云访问令牌（Bearer）
}

export type Published = {
  version: string
  published_at: string
  url: string
}

export type Application = {
  name: string
  title: string
  description: string
  codebase: string
  manifest?: unknown
  status: string
  preview_url: string
  access_url: string
  published?: Published
  created_at: string
  updated_at: string
}

export type CodebaseFile = {
  name: string
  size: number
  etag: string
  updated_at: string
}

export type FileChange = {
  action: 'create' | 'update' | 'delete' | string
  path: string
  size?: number
}

export type ApplyResult = {
  codebase: string
  applied: number
  changes: FileChange[]
}

export type RunResult = {
  app: string
  preview_url: string
}

export type PublishResult = {
  app: string
  version: string
  url: string
  published_at: string
}

export class ApiError extends Error {
  status: number
  code: string
  details?: unknown

  constructor(status: number, code: string, message: string, details?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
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
          token: '',
        }
      }
    } catch {
      // 配置损坏时回默认值
    }
  }
  return { baseUrl: DEFAULT_BASE_URL, token: '' }
}

export function saveConfig(config: ConnectionConfig): void {
  // 只落服务地址；访问令牌由身份云客户端（quanttide-auth）自己保存
  const next = { baseUrl: normalizeBaseUrl(config.baseUrl) }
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
  if (config.token) headers['Authorization'] = `Bearer ${config.token}`
  return headers
}

async function responseError(response: Response): Promise<ApiError> {
  let code = ''
  let message = ''
  let details: unknown
  try {
    const raw = await response.text()
    if (raw) {
      try {
        const parsed = JSON.parse(raw) as {
          error?: { code?: string; message?: string; details?: unknown }
        }
        code = parsed.error?.code ?? ''
        message = parsed.error?.message ?? ''
        details = parsed.error?.details
      } catch {
        message = raw
      }
    }
  } catch {
    // 忽略读取失败
  }
  if (!message) message = response.statusText || `请求失败（${response.status}）`
  return new ApiError(response.status, code || 'request_failed', message, details)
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

export function userFacingError(error: unknown, fallback: string): string {
  if (error instanceof ApiError) {
    switch (error.status) {
      case 401:
        return '登录已过期，请重新登录'
      case 403:
        return '没有权限执行该操作'
      case 404:
        return '目标不存在或已下线'
      case 409:
        return '操作冲突，请稍后重试'
      case 422:
        return error.message || '内容不合法，请检查应用结构'
      default:
        return error.message || fallback
    }
  }
  if (error instanceof Error && error.message) return error.message
  return fallback
}

export function listApplications(config: ConnectionConfig): Promise<Application[]> {
  return requestJson<{ applications: Application[] }>(config, '/applications').then(
    (data) => data.applications ?? [],
  )
}

export function getApplication(config: ConnectionConfig, app: string): Promise<Application> {
  return requestJson<Application>(config, `/applications/${encodeURIComponent(app)}`)
}

export function createApplication(
  config: ConnectionConfig,
  input: { name: string; title: string; description?: string },
): Promise<Application> {
  return requestJson<Application>(config, '/applications', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

export function runApplication(config: ConnectionConfig, app: string): Promise<RunResult> {
  return requestJson<RunResult>(config, `/applications/${encodeURIComponent(app)}/run`, {
    method: 'POST',
  })
}

export function publishApplication(config: ConnectionConfig, app: string): Promise<PublishResult> {
  return requestJson<PublishResult>(config, `/applications/${encodeURIComponent(app)}/publish`, {
    method: 'POST',
  })
}

export function listCodebaseFiles(
  config: ConnectionConfig,
  codebase: string,
): Promise<CodebaseFile[]> {
  return requestJson<{ files: CodebaseFile[] }>(
    config,
    `/codebases/${encodeURIComponent(codebase)}/files`,
  ).then((data) => data.files ?? [])
}

export async function fetchCodebaseFile(
  config: ConnectionConfig,
  codebase: string,
  path: string,
): Promise<string> {
  let response: Response
  try {
    response = await fetch(
      apiUrl(
        config,
        `/codebases/${encodeURIComponent(codebase)}/files/${encodeURIComponent(path)}`,
      ),
      { headers: headersOf(config, 'text/plain, */*;q=0.8') },
    )
  } catch {
    throw new ApiError(0, 'network_error', '无法连接服务，请检查服务地址与网络')
  }
  if (!response.ok) throw await responseError(response)
  return response.text()
}

export function newSessionId(): string {
  const random = Math.random().toString(36).slice(2, 8)
  return `s${Date.now().toString(36)}${random}`
}

function eventText(payload: unknown): string {
  if (typeof payload === 'string') return payload
  if (!payload || typeof payload !== 'object') return ''
  const obj = payload as Record<string, unknown>
  for (const key of ['text', 'delta', 'content', 'message', 'output']) {
    const value = obj[key]
    if (typeof value === 'string') return value
  }
  return ''
}

function eventErrorMessage(payload: unknown, fallback: string): string {
  if (payload && typeof payload === 'object') {
    const obj = payload as Record<string, unknown>
    const value = obj.message ?? obj.error
    if (typeof value === 'string' && value) return value
  }
  if (typeof payload === 'string' && payload) return payload
  return fallback
}

function handleSseBlock(block: string, onText: (text: string) => void): string {
  if (!block.trim()) return ''
  let event = ''
  const dataLines: string[] = []
  for (const line of block.split(/\r?\n/)) {
    if (line.startsWith('event:')) event = line.slice(6).trim()
    else if (line.startsWith('data:')) dataLines.push(line.slice(5).trimStart())
  }
  if (dataLines.length === 0) return ''
  const raw = dataLines.join('\n')
  let payload: unknown = raw
  try {
    payload = JSON.parse(raw)
  } catch {
    // 非 JSON 数据按纯文本处理
  }
  if (event === 'error') {
    throw new ApiError(0, 'stream_error', eventErrorMessage(payload, '助手返回错误'))
  }
  if (event === 'done' || event === 'end') return ''
  const text = eventText(payload)
  if (!text) return ''
  onText(text)
  return text
}

export async function sendAssistantMessage(
  config: ConnectionConfig,
  sessionId: string,
  input: { message: string; codebase?: string },
  onText?: (text: string) => void,
): Promise<string> {
  let response: Response
  try {
    response = await fetch(
      apiUrl(config, `/assistant/sessions/${encodeURIComponent(sessionId)}/messages`),
      {
        method: 'POST',
        headers: {
          ...headersOf(config, 'text/event-stream'),
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(input),
      },
    )
  } catch {
    throw new ApiError(0, 'network_error', '无法连接服务，请检查服务地址与网络')
  }
  if (!response.ok) throw await responseError(response)

  let full = ''
  const consume = (block: string) => {
    const text = handleSseBlock(block, (delta) => onText?.(delta))
    full += text
  }

  const reader = response.body?.getReader?.()
  if (!reader) {
    const raw = await response.text()
    for (const block of raw.split(/\r?\n\r?\n/)) consume(block)
    return full
  }

  const decoder = new TextDecoder()
  let buffer = ''
  while (true) {
    const { value, done } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    while (true) {
      const match = buffer.match(/\r?\n\r?\n/)
      if (!match || match.index === undefined) break
      consume(buffer.slice(0, match.index))
      buffer = buffer.slice(match.index + match[0].length)
    }
  }
  buffer += decoder.decode()
  if (buffer.trim()) consume(buffer)
  return full
}

export function listCodebaseChanges(
  config: ConnectionConfig,
  sessionId: string,
  codebase: string,
): Promise<FileChange[]> {
  const query = new URLSearchParams({ codebase }).toString()
  return requestJson<{ codebase: string; changes: FileChange[] }>(
    config,
    `/assistant/sessions/${encodeURIComponent(sessionId)}/codebase/changes?${query}`,
  ).then((data) => data.changes ?? [])
}

export function applyCodebaseChanges(
  config: ConnectionConfig,
  sessionId: string,
  codebase: string,
): Promise<ApplyResult> {
  return requestJson<ApplyResult>(
    config,
    `/assistant/sessions/${encodeURIComponent(sessionId)}/codebase/apply`,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ codebase }),
    },
  )
}

export async function deleteSession(config: ConnectionConfig, sessionId: string): Promise<void> {
  let response: Response
  try {
    response = await fetch(apiUrl(config, `/assistant/sessions/${encodeURIComponent(sessionId)}`), {
      method: 'DELETE',
      headers: headersOf(config),
    })
  } catch {
    throw new ApiError(0, 'network_error', '无法连接服务，请检查服务地址与网络')
  }
  if (!response.ok) throw await responseError(response)
}
