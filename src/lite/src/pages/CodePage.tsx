import { useEffect, useState } from 'react'
import type { ChangeEvent } from 'react'
import {
  fetchFileText,
  isHtmlFile,
  listCodebases,
  listDeliverables,
  listFiles,
} from '../api/codeClient'
import type { Codebase, ConnectionConfig, Deliverable, DeliverableFile } from '../api/codeClient'

function messageOf(error: unknown, fallback: string): string {
  return error instanceof Error && error.message ? error.message : fallback
}

/** 「代码」页：按代码库 → 交付物 → 文件逐级浏览，HTML 进 iframe，其余按文本展示。 */
export default function CodePage({ config }: { config: ConnectionConfig }) {
  const [codebases, setCodebases] = useState<Codebase[]>([])
  const [codebase, setCodebase] = useState('')
  const [deliverables, setDeliverables] = useState<Deliverable[]>([])
  const [deliverable, setDeliverable] = useState('')
  const [files, setFiles] = useState<DeliverableFile[]>([])
  const [fileName, setFileName] = useState('')
  const [content, setContent] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const loadFilesFor = async (nextCodebase: string, nextDeliverable: string) => {
    const list = await listFiles(config, nextCodebase, nextDeliverable)
    setFiles(list)
    const first = list[0]?.name ?? ''
    setFileName(first)
    setContent('')
    if (first) {
      setContent(await fetchFileText(config, nextCodebase, nextDeliverable, first))
    }
  }

  const loadDeliverablesFor = async (nextCodebase: string) => {
    const list = await listDeliverables(config, nextCodebase)
    setDeliverables(list)
    const first = list[0]?.id ?? ''
    setDeliverable(first)
    setFiles([])
    setFileName('')
    setContent('')
    if (first) await loadFilesFor(nextCodebase, first)
  }

  const loadAll = async () => {
    setError('')
    setLoading(true)
    try {
      const list = await listCodebases(config)
      setCodebases(list)
      const first = list[0]?.name ?? ''
      setCodebase(first)
      setDeliverables([])
      setDeliverable('')
      setFiles([])
      setFileName('')
      setContent('')
      if (first) await loadDeliverablesFor(first)
    } catch (err) {
      setError(messageOf(err, '加载失败'))
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    let cancelled = false
    const run = async () => {
      setError('')
      setLoading(true)
      try {
        const list = await listCodebases(config)
        if (cancelled) return
        setCodebases(list)
        const first = list[0]?.name ?? ''
        setCodebase(first)
        setDeliverables([])
        setDeliverable('')
        setFiles([])
        setFileName('')
        setContent('')
        if (!first) return
        const ds = await listDeliverables(config, first)
        if (cancelled) return
        setDeliverables(ds)
        const d = ds[0]?.id ?? ''
        setDeliverable(d)
        if (!d) return
        const fs = await listFiles(config, first, d)
        if (cancelled) return
        setFiles(fs)
        const f = fs[0]?.name ?? ''
        setFileName(f)
        if (!f) return
        const text = await fetchFileText(config, first, d, f)
        if (!cancelled) setContent(text)
      } catch (err) {
        if (!cancelled) setError(messageOf(err, '加载失败'))
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    void run()
    return () => {
      cancelled = true
    }
  }, [config])

  const onCodebaseChange = async (event: ChangeEvent<HTMLSelectElement>) => {
    const next = event.target.value
    setCodebase(next)
    setError('')
    setDeliverables([])
    setDeliverable('')
    setFiles([])
    setFileName('')
    setContent('')
    if (!next) return
    setLoading(true)
    try {
      await loadDeliverablesFor(next)
    } catch (err) {
      setError(messageOf(err, '加载交付物失败'))
    } finally {
      setLoading(false)
    }
  }

  const onDeliverableChange = async (event: ChangeEvent<HTMLSelectElement>) => {
    const next = event.target.value
    setDeliverable(next)
    setError('')
    setFiles([])
    setFileName('')
    setContent('')
    if (!codebase || !next) return
    setLoading(true)
    try {
      await loadFilesFor(codebase, next)
    } catch (err) {
      setError(messageOf(err, '加载文件失败'))
    } finally {
      setLoading(false)
    }
  }

  const onFileChange = async (event: ChangeEvent<HTMLSelectElement>) => {
    const next = event.target.value
    setFileName(next)
    setError('')
    setContent('')
    if (!codebase || !deliverable || !next) return
    setLoading(true)
    try {
      setContent(await fetchFileText(config, codebase, deliverable, next))
    } catch (err) {
      setError(messageOf(err, '读取文件失败'))
    } finally {
      setLoading(false)
    }
  }

  const html = fileName !== '' && isHtmlFile(fileName)

  return (
    <section className="codePage">
      <div className="pageHeader">
        <h2>代码</h2>
        <button type="button" onClick={() => void loadAll()} disabled={loading}>
          刷新
        </button>
      </div>

      <div className="selectorBar">
        <label>
          代码库
          <select value={codebase} onChange={onCodebaseChange} disabled={loading || codebases.length === 0}>
            {codebases.length === 0 ? <option value="">暂无代码库</option> : null}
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
            onChange={onDeliverableChange}
            disabled={loading || deliverables.length === 0}
          >
            {deliverables.length === 0 ? <option value="">暂无交付物</option> : null}
            {deliverables.map((item) => (
              <option key={item.id} value={item.id}>
                {item.title}（{item.status}）
              </option>
            ))}
          </select>
        </label>
        <label>
          文件
          <select value={fileName} onChange={onFileChange} disabled={loading || files.length === 0}>
            {files.length === 0 ? <option value="">暂无文件</option> : null}
            {files.map((item) => (
              <option key={item.name} value={item.name}>
                {item.name}
              </option>
            ))}
          </select>
        </label>
      </div>

      {error ? <p className="errorText">{error}</p> : null}

      {content === '' ? (
        <p className="hintText">
          {loading ? '加载中…' : '选择交付物中的文件后在此查看。'}
        </p>
      ) : html ? (
        <iframe
          className="previewFrame"
          title={`HTML 预览：${fileName}`}
          sandbox="allow-scripts"
          srcDoc={content}
        />
      ) : (
        <pre className="codeText">{content}</pre>
      )}
    </section>
  )
}
