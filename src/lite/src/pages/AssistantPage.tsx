import { useEffect, useRef, useState } from 'react'
import type { ChangeEvent, FormEvent } from 'react'
import {
  applyDeliverableChanges,
  deleteSession,
  listCodebases,
  listDeliverableChanges,
  listDeliverables,
  newSessionId,
  sendAssistantMessage,
} from '../api/codeClient'
import type {
  Codebase,
  ConnectionConfig,
  Deliverable,
  DeliverableChange,
} from '../api/codeClient'

type ChatMessage = {
  role: 'user' | 'assistant'
  content: string
}

function messageOf(error: unknown, fallback: string): string {
  return error instanceof Error && error.message ? error.message : fallback
}

function actionLabel(action: string): string {
  if (action === 'create') return '新增'
  if (action === 'update') return '修改'
  if (action === 'delete') return '删除'
  return action
}

/** 「助手」页：带代码库/交付物上下文的对话；可查看并应用沙箱变更。 */
export default function AssistantPage({ config }: { config: ConnectionConfig }) {
  const [sessionId, setSessionId] = useState(() => newSessionId())
  const [codebases, setCodebases] = useState<Codebase[]>([])
  const [codebase, setCodebase] = useState('')
  const [deliverables, setDeliverables] = useState<Deliverable[]>([])
  const [deliverable, setDeliverable] = useState('')
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const [changes, setChanges] = useState<DeliverableChange[]>([])
  const [applying, setApplying] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const logRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    let cancelled = false
    const run = async () => {
      try {
        const list = await listCodebases(config)
        if (cancelled) return
        setCodebases(list)
        const first = list[0]?.name ?? ''
        setCodebase(first)
        setDeliverables([])
        setDeliverable('')
        if (!first) return
        const ds = await listDeliverables(config, first)
        if (cancelled) return
        setDeliverables(ds)
        setDeliverable(ds[0]?.id ?? '')
      } catch (err) {
        if (!cancelled) setError(messageOf(err, '加载代码库失败'))
      }
    }
    void run()
    return () => {
      cancelled = true
    }
  }, [config])

  useEffect(() => {
    logRef.current?.scrollTo?.({ top: logRef.current.scrollHeight })
  }, [messages])

  const onCodebaseChange = async (event: ChangeEvent<HTMLSelectElement>) => {
    const next = event.target.value
    setCodebase(next)
    setDeliverable('')
    setDeliverables([])
    setChanges([])
    setError('')
    if (!next) return
    try {
      const list = await listDeliverables(config, next)
      setDeliverables(list)
      setDeliverable(list[0]?.id ?? '')
    } catch (err) {
      setError(messageOf(err, '加载交付物失败'))
    }
  }

  const refreshChanges = async () => {
    if (!codebase || !deliverable) return
    setError('')
    try {
      const list = await listDeliverableChanges(config, sessionId, codebase, deliverable)
      setChanges(list)
    } catch (err) {
      setError(messageOf(err, '读取变更失败'))
    }
  }

  const send = async (event?: FormEvent) => {
    event?.preventDefault()
    const text = input.trim()
    if (!text || sending) return
    setInput('')
    setSending(true)
    setError('')
    setNotice('')
    setMessages((prev) => [...prev, { role: 'user', content: text }, { role: 'assistant', content: '' }])
    try {
      await sendAssistantMessage(
        config,
        sessionId,
        {
          message: text,
          ...(codebase ? { codebase } : {}),
          ...(deliverable ? { deliverable } : {}),
        },
        (delta) => {
          setMessages((prev) => {
            const next = [...prev]
            const last = next[next.length - 1]
            if (last && last.role === 'assistant') {
              next[next.length - 1] = { ...last, content: last.content + delta }
            }
            return next
          })
        },
      )
      if (codebase && deliverable) {
        try {
          const list = await listDeliverableChanges(config, sessionId, codebase, deliverable)
          setChanges(list)
        } catch {
          // 变更检查失败不遮挡对话结果
        }
      }
    } catch (err) {
      setError(messageOf(err, '发送失败'))
      setMessages((prev) => {
        const next = [...prev]
        const last = next[next.length - 1]
        if (last && last.role === 'assistant' && last.content === '') next.pop()
        return next
      })
    } finally {
      setSending(false)
    }
  }

  const applyChanges = async () => {
    if (!codebase || !deliverable) return
    setApplying(true)
    setError('')
    setNotice('')
    try {
      const result = await applyDeliverableChanges(config, sessionId, codebase, deliverable)
      setChanges([])
      setNotice(`已写回 ${result.applied} 个变更`)
    } catch (err) {
      setError(messageOf(err, '写回失败'))
    } finally {
      setApplying(false)
    }
  }

  const startNewSession = async () => {
    const old = sessionId
    setSessionId(newSessionId())
    setMessages([])
    setChanges([])
    setNotice('')
    setError('')
    try {
      await deleteSession(config, old)
    } catch {
      // 旧会话释放失败不影响新会话
    }
  }

  return (
    <section className="assistantPage">
      <div className="pageHeader">
        <h2>助手</h2>
        <button type="button" onClick={() => void startNewSession()} disabled={sending}>
          新会话
        </button>
      </div>

      <div className="selectorBar">
        <label>
          代码库
          <select value={codebase} onChange={onCodebaseChange} disabled={sending}>
            <option value="">不指定</option>
            {codebases.map((item) => (
              <option key={item.name} value={item.name}>
                {item.title}（{item.name}）
              </option>
            ))}
          </select>
        </label>
        <label>
          交付物
          <select
            value={deliverable}
            onChange={(event) => setDeliverable(event.target.value)}
            disabled={sending || !codebase}
          >
            <option value="">不指定</option>
            {deliverables.map((item) => (
              <option key={item.id} value={item.id}>
                {item.title}（{item.status}）
              </option>
            ))}
          </select>
        </label>
        <button
          type="button"
          onClick={() => void refreshChanges()}
          disabled={!codebase || !deliverable || sending}
        >
          检查变更
        </button>
      </div>

      {error ? <p className="errorText">{error}</p> : null}
      {notice ? <p className="noticeText">{notice}</p> : null}

      {changes.length > 0 ? (
        <section className="changesPanel">
          <h3>待写回变更</h3>
          <ul>
            {changes.map((change) => (
              <li key={`${change.action}-${change.path}`}>
                {actionLabel(change.action)} {change.path}
              </li>
            ))}
          </ul>
          <button type="button" onClick={() => void applyChanges()} disabled={applying}>
            {applying ? '写回中…' : '应用到交付物'}
          </button>
        </section>
      ) : null}

      <div className="chatLog" ref={logRef} aria-live="polite">
        {messages.length === 0 ? (
          <p className="hintText">描述要生成或修改的内容，助手会同步交付物文件到工作区。</p>
        ) : (
          messages.map((message, index) => (
            <article key={index} className={`message message--${message.role}`}>
              <span>{message.role === 'user' ? '我' : '助手'}</span>
              <p>
                {message.content ||
                  (sending && index === messages.length - 1 ? '思考中…' : '')}
              </p>
            </article>
          ))
        )}
      </div>

      <form className="composer" onSubmit={(event) => void send(event)}>
        <textarea
          value={input}
          onChange={(event) => setInput(event.target.value)}
          placeholder="描述要生成或修改的内容"
          rows={2}
        />
        <button type="submit" disabled={sending || input.trim() === ''}>
          {sending ? '生成中…' : '发送'}
        </button>
      </form>
    </section>
  )
}
