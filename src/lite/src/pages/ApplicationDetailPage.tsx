import { useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import {
  applyCodebaseChanges,
  deleteSession,
  getApplication,
  listCodebaseChanges,
  newSessionId,
  publishApplication,
  runApplication,
  sendAssistantMessage,
  userFacingError,
} from '../api/codeClient'
import type {
  Application,
  ConnectionConfig,
  FileChange,
} from '../api/codeClient'

type ChatMessage = {
  role: 'user' | 'assistant'
  content: string
}

type Props = {
  config: ConnectionConfig
  appName: string
  initialPrompt?: string
  onBack: () => void
  onInitialPromptConsumed?: () => void
}

function actionLabel(action: string): string {
  if (action === 'create') return '新增'
  if (action === 'update') return '修改'
  if (action === 'delete') return '删除'
  return action
}

function statusLabel(status: string): string {
  if (status === 'published') return '已发布'
  if (status === 'draft') return '草稿'
  return status || '草稿'
}

/** 应用详情页：对话与写回、Runner 预览 iframe、发布区。 */
export default function ApplicationDetailPage({
  config,
  appName,
  initialPrompt,
  onBack,
  onInitialPromptConsumed,
}: Props) {
  	const [app, setApp] = useState<Application | null>(null)
  const [loading, setLoading] = useState(Boolean(config.token))
  const [loadError, setLoadError] = useState('')
  const [sessionId, setSessionId] = useState(() => newSessionId())
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const [changes, setChanges] = useState<FileChange[]>([])
  const [applying, setApplying] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [previewUrl, setPreviewUrl] = useState('')
  const [previewNonce, setPreviewNonce] = useState(0)
  const [startingPreview, setStartingPreview] = useState(false)
  const [publishing, setPublishing] = useState(false)
  const [publishError, setPublishError] = useState('')
  const logRef = useRef<HTMLDivElement>(null)
  const initialSentRef = useRef(false)

  	useEffect(() => {
    if (!config.token) return
    let cancelled = false
    setLoading(true)
    setLoadError('')
    getApplication(config, appName)
      .then((data) => {
        if (cancelled) return
        setApp(data)
        setPreviewUrl(data.preview_url || '')
        setLoading(false)
      })
      .catch((err) => {
        if (cancelled) return
        setLoadError(userFacingError(err, '加载应用失败'))
        setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [config, appName])

  useEffect(() => {
    logRef.current?.scrollTo?.({ top: logRef.current.scrollHeight })
  }, [messages])

  const codebase = app ? app.codebase || app.name : ''

  const sendPrompt = async (raw: string) => {
    const text = raw.trim()
    if (!text || sending || !codebase) return
    setSending(true)
    setError('')
    setNotice('')
    setMessages((prev) => [...prev, { role: 'user', content: text }, { role: 'assistant', content: '' }])
    try {
      await sendAssistantMessage(
        config,
        sessionId,
        { message: text, codebase },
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
      try {
        const list = await listCodebaseChanges(config, sessionId, codebase)
        setChanges(list)
      } catch {
        // 变更检查失败不遮挡对话结果
      }
    } catch (err) {
      setError(userFacingError(err, '发送失败'))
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

  useEffect(() => {
    if (!app || !initialPrompt || initialSentRef.current) return
    initialSentRef.current = true
    onInitialPromptConsumed?.()
    void sendPrompt(initialPrompt)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [app, initialPrompt])

  const send = async (event?: FormEvent) => {
    event?.preventDefault()
    const text = input.trim()
    if (!text || sending) return
    setInput('')
    await sendPrompt(text)
  }

  const refreshChanges = async () => {
    if (!codebase) return
    setError('')
    try {
      const list = await listCodebaseChanges(config, sessionId, codebase)
      setChanges(list)
      if (list.length === 0) setNotice('没有待写回变更')
    } catch (err) {
      setError(userFacingError(err, '读取变更失败'))
    }
  }

  const applyChanges = async () => {
    if (!codebase) return
    setApplying(true)
    setError('')
    setNotice('')
    try {
      const result = await applyCodebaseChanges(config, sessionId, codebase)
      setChanges([])
      setNotice(`已写回 ${result.applied} 个变更`)
      if (previewUrl) setPreviewNonce((value) => value + 1)
    } catch (err) {
      setError(userFacingError(err, '写回失败'))
    } finally {
      setApplying(false)
    }
  }

  const startPreview = async () => {
    if (!app) return
    setStartingPreview(true)
    setError('')
    try {
      const result = await runApplication(config, app.name)
      setPreviewUrl(result.preview_url)
      setPreviewNonce((value) => value + 1)
      setApp((prev) => (prev ? { ...prev, preview_url: result.preview_url } : prev))
    } catch (err) {
      setError(userFacingError(err, '运行预览失败'))
    } finally {
      setStartingPreview(false)
    }
  }

  const publish = async () => {
    if (!app) return
    setPublishing(true)
    setPublishError('')
    setNotice('')
    try {
      const result = await publishApplication(config, app.name)
      setApp((prev) =>
        prev
          ? {
              ...prev,
              status: 'published',
              access_url: result.url,
              published: {
                version: result.version,
                published_at: result.published_at,
                url: result.url,
              },
            }
          : prev,
      )
      setNotice(`已发布 ${result.version}`)
    } catch (err) {
      setPublishError(userFacingError(err, '发布失败'))
    } finally {
      setPublishing(false)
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

  const copyLink = async (url: string) => {
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(url)
        setNotice('访问链接已复制')
        return
      }
    } catch {
      // 回退到提示
    }
    setNotice(`访问链接：${url}`)
  }

  	if (!config.token) {
      return (
        <section className="detailPage">
          <div className="pageHeader">
            <button type="button" onClick={onBack}>
              返回应用列表
            </button>
            <h2>{appName}</h2>
          </div>
          <p className="errorText" role="alert">
            请先登录身份云，再打开应用。
          </p>
        </section>
      )
    }

    if (loading) {
    return (
      <section className="detailPage">
        <div className="pageHeader">
          <button type="button" onClick={onBack}>
            返回应用列表
          </button>
          <h2>加载中…</h2>
        </div>
      </section>
    )
  }

  if (loadError || !app) {
    return (
      <section className="detailPage">
        <div className="pageHeader">
          <button type="button" onClick={onBack}>
            返回应用列表
          </button>
          <h2>{appName}</h2>
        </div>
        <p className="errorText" role="alert">{loadError || '应用不存在'}</p>
      </section>
    )
  }

  const accessUrl = app.published?.url || app.access_url || ''

  return (
    <section className="detailPage">
      <div className="pageHeader">
        <div className="detailTitle">
          <button type="button" onClick={onBack}>
            返回应用列表
          </button>
          <h2>{app.title || app.name}</h2>
          <span className={`statusBadge statusBadge--${app.status}`}>{statusLabel(app.status)}</span>
        </div>
        <button type="button" onClick={() => void startNewSession()} disabled={sending}>
          新会话
        </button>
      </div>

      {error ? <p className="errorText" role="alert">{error}</p> : null}
      {notice ? <p className="noticeText" role="status">{notice}</p> : null}

      <div className="detailGrid">
        <section className="detailSection detailSection--chat" aria-label="对话">
          <div className="sectionHead">
            <h3>对话</h3>
            <button type="button" onClick={() => void refreshChanges()} disabled={sending}>
              检查变更
            </button>
          </div>

          {changes.length > 0 ? (
            <section className="changesPanel">
              <h4>待写回变更</h4>
              <ul>
                {changes.map((change) => (
                  <li key={`${change.action}-${change.path}`}>
                    {actionLabel(change.action)} {change.path}
                  </li>
                ))}
              </ul>
              <button type="button" onClick={() => void applyChanges()} disabled={applying}>
                {applying ? '写回中…' : '写回应用'}
              </button>
            </section>
          ) : null}

          <div className="chatLog" ref={logRef} aria-live="polite">
            {messages.length === 0 ? (
              <p className="hintText">描述要生成或修改的内容，助手会直接修改应用草稿。</p>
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

        <section className="detailSection detailSection--preview" aria-label="预览">
          <div className="sectionHead">
            <h3>预览</h3>
            <button type="button" onClick={() => void startPreview()} disabled={startingPreview}>
              {startingPreview ? '启动中…' : previewUrl ? '刷新预览' : '运行预览'}
            </button>
          </div>
          {previewUrl ? (
            <>
              <iframe
                key={`${previewUrl}-${previewNonce}`}
                className="previewFrame"
                src={previewUrl}
                title="应用预览"
                sandbox="allow-scripts allow-same-origin allow-forms"
              />
              <p className="appCard__meta">
                <a href={previewUrl} target="_blank" rel="noreferrer">
                  在新窗口打开预览
                </a>
              </p>
            </>
          ) : (
            <p className="hintText">点击「运行预览」查看应用草稿。</p>
          )}
        </section>

        <section className="detailSection detailSection--publish" aria-label="发布">
          <div className="sectionHead">
            <h3>发布</h3>
            <button type="button" onClick={() => void publish()} disabled={publishing}>
              {publishing ? '发布中…' : app.status === 'published' ? '重新发布' : '发布当前版本'}
            </button>
          </div>
          {publishError ? <p className="errorText" role="alert">{publishError}</p> : null}
          {accessUrl ? (
            <div className="publishResult">
              <p>
                {app.published?.version ? `当前版本 ${app.published.version}` : '已发布'}
                {app.published?.published_at ? `（${app.published.published_at}）` : ''}
              </p>
              <p className="publishLink">
                <a href={accessUrl} target="_blank" rel="noreferrer">
                  {accessUrl}
                </a>
                <button type="button" onClick={() => void copyLink(accessUrl)}>
                  复制链接
                </button>
              </p>
            </div>
          ) : (
            <p className="hintText">发布后会生成可以分享给真实用户的访问链接。</p>
          )}
        </section>
      </div>
    </section>
  )
}
