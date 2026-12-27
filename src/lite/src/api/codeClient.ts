export const DEFAULT_BASE_URL = 'https://api.quanttide.com/qtcloud-code'

const CONFIG_KEY = 'qtcloud-code-lite.connection'

export type ConnectionConfig = {
  baseUrl: string
  token: string // 身份云访问令牌（Bearer）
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

export type DeliverableChange = {
  action: 'create' | 'update' | 'delete' | string
  path: string
  size?: number
}

export type ApplyResult = {
  codebase: string
  deliverable: string
  applied: number
  changes: DeliverableChange[]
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

function handleSseBlock(
  block: string,
  onText: (text: string) => void,
): string {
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
  input: { message: string; codebase?: string; deliverable?: string },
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

export function listDeliverableChanges(
  config: ConnectionConfig,
  sessionId: string,
  codebase: string,
  deliverable: string,
): Promise<DeliverableChange[]> {
  const query = new URLSearchParams({ codebase, deliverable }).toString()
  return requestJson<{ changes: DeliverableChange[] }>(
    config,
    `/assistant/sessions/${encodeURIComponent(sessionId)}/deliverable/changes?${query}`,
  ).then((data) => data.changes ?? [])
}

export function applyDeliverableChanges(
  config: ConnectionConfig,
  sessionId: string,
  codebase: string,
  deliverable: string,
): Promise<ApplyResult> {
  return requestJson<ApplyResult>(
    config,
    `/assistant/sessions/${encodeURIComponent(sessionId)}/deliverable/apply`,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ codebase, deliverable }),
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

export function isHtmlFile(name: string): boolean {
  const lower = name.toLowerCase()
  return lower.endsWith('.html') || lower.endsWith('.htm')
}
