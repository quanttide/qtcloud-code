import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import {
  createApplication,
  listApplications,
  userFacingError,
} from '../api/codeClient'
import type { Application, ConnectionConfig } from '../api/codeClient'

type Props = {
  config: ConnectionConfig
  onOpenApp: (app: string, initialPrompt?: string) => void
}

function statusLabel(status: string): string {
  if (status === 'published') return '已发布'
  if (status === 'draft') return '草稿'
  return status || '草稿'
}

/** 应用列表页：列出应用、展示状态与访问链接，创建应用并进入详情。 */
export default function ApplicationListPage({ config, onOpenApp }: Props) {
  const [apps, setApps] = useState<Application[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [showCreate, setShowCreate] = useState(false)
  const [name, setName] = useState('')
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [requirement, setRequirement] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [formError, setFormError] = useState('')

  	useEffect(() => {
    if (!config.token) return
    let cancelled = false
    setLoading(true)
    setError('')
    listApplications(config)
      .then((list) => {
        if (cancelled) return
        setApps(list)
        setLoading(false)
      })
      .catch((err) => {
        if (cancelled) return
        setError(userFacingError(err, '加载应用失败'))
        setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [config])

  const submitCreate = async (event: FormEvent) => {
    event.preventDefault()
    if (!name.trim() || !title.trim()) {
      setFormError('请填写应用标识和标题')
      return
    }
    setSubmitting(true)
    setFormError('')
    try {
      const created = await createApplication(config, {
        name: name.trim(),
        title: title.trim(),
        ...(description.trim() ? { description: description.trim() } : {}),
      })
      const prompt = requirement.trim()
      setShowCreate(false)
      setName('')
      setTitle('')
      setDescription('')
      setRequirement('')
      onOpenApp(created.name, prompt || undefined)
    } catch (err) {
      setFormError(userFacingError(err, '创建应用失败'))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <section className="appListPage">
      <div className="pageHeader">
        <h2>我的应用</h2>
        <button
          type="button"
          onClick={() => {
            setShowCreate((value) => !value)
            setFormError('')
          }}
          disabled={!config.token}
        >
          {showCreate ? '收起创建' : '创建应用'}
        </button>
      </div>

      {!config.token ? <p className="hintText">请先在上方登录身份云，再查看或创建应用。</p> : null}
      {error ? <p className="errorText" role="alert">{error}</p> : null}

      {showCreate ? (
        <form className="createPanel" onSubmit={(event) => void submitCreate(event)}>
          <h3>创建应用</h3>
          <label>
            应用标识
            <input
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder="class-manager"
              disabled={submitting}
            />
          </label>
          <label>
            标题
            <input
              value={title}
              onChange={(event) => setTitle(event.target.value)}
              placeholder="班级管理"
              disabled={submitting}
            />
          </label>
          <label>
            说明
            <input
              value={description}
              onChange={(event) => setDescription(event.target.value)}
              placeholder="管理班级、登记学员、查询记录"
              disabled={submitting}
            />
          </label>
          <label>
            首条需求
            <textarea
              value={requirement}
              onChange={(event) => setRequirement(event.target.value)}
              placeholder="描述你需要的应用，例如：做一个班级管理应用，可以管理班级、登记学员、查询记录"
              rows={3}
              disabled={submitting}
            />
          </label>
          {formError ? <p className="errorText" role="alert">{formError}</p> : null}
          <button type="submit" disabled={submitting}>
            {submitting ? '创建中…' : '创建并生成'}
          </button>
        </form>
      ) : null}

      {config.token && loading ? <p className="hintText">加载中…</p> : null}

      {config.token && !loading && !error && apps.length === 0 ? (
        <div className="emptyState">
          <h3>还没有应用</h3>
          <p className="hintText">描述你的需求，让助手生成一个可以运行和发布的应用。</p>
          <button type="button" onClick={() => setShowCreate(true)}>
            创建第一个应用
          </button>
        </div>
      ) : null}

      		{config.token && apps.length > 0 ? (
        <div className="appGrid">
          {apps.map((app) => (
            <article key={app.name} className="appCard">
              <div className="appCard__head">
                <h3>{app.title || app.name}</h3>
                <span className={`statusBadge statusBadge--${app.status}`}>{statusLabel(app.status)}</span>
              </div>
              <p className="appCard__meta">{app.name}</p>
              {app.description ? <p className="appCard__desc">{app.description}</p> : null}
              <p className="appCard__meta">
                {app.updated_at ? `更新于 ${app.updated_at}` : '尚无更新时间'}
              </p>
              <div className="appCard__actions">
                <button type="button" onClick={() => onOpenApp(app.name)}>
                  打开应用
                </button>
                {app.access_url ? (
                  <a href={app.access_url} target="_blank" rel="noreferrer">
                    访问链接
                  </a>
                ) : null}
              </div>
            </article>
          ))}
        </div>
      ) : null}
    </section>
  )
}
