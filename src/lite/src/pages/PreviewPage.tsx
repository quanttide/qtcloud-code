import { useState } from 'react'
import type { ChangeEvent } from 'react'
import {
  fetchFileText,
  listCodebases,
  listDeliverables,
  listFiles,
  loadConfig,
  saveConfig,
} from '../api/codeClient'
import type { Codebase, ConnectionConfig, Deliverable, DeliverableFile } from '../api/codeClient'

function isHtmlFile(name: string): boolean {
  const lower = name.toLowerCase()
  return lower.endsWith('.html') || lower.endsWith('.htm')
}

export default function PreviewPage() {
  const initial = loadConfig()
  const [baseUrl, setBaseUrl] = useState(initial.baseUrl)
  const [token, setToken] = useState(initial.token)
  const [codebases, setCodebases] = useState<Codebase[]>([])
  const [codebase, setCodebase] = useState('')
  const [deliverables, setDeliverables] = useState<Deliverable[]>([])
  const [deliverable, setDeliverable] = useState('')
  const [files, setFiles] = useState<DeliverableFile[]>([])
  const [htmlFile, setHtmlFile] = useState('')
  const [html, setHtml] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const configOf = (): ConnectionConfig => ({ baseUrl, token })

  const loadDeliverablesFor = async (cfg: ConnectionConfig, nextCodebase: string) => {
    const list = await listDeliverables(cfg, nextCodebase)
    setDeliverables(list)
    const first = list[0]?.id ?? ''
    setDeliverable(first)
    setFiles([])
    setHtmlFile('')
    setHtml('')
    if (first) await loadFilesFor(cfg, nextCodebase, first)
  }

  const loadFilesFor = async (cfg: ConnectionConfig, nextCodebase: string, nextDeliverable: string) => {
    const list = await listFiles(cfg, nextCodebase, nextDeliverable)
    const htmlFiles = list.filter((file) => isHtmlFile(file.name))
    setFiles(htmlFiles)
    setHtml('')
    if (htmlFiles.length > 0) {
      const first = htmlFiles[0].name
      setHtmlFile(first)
      setHtml(await fetchFileText(cfg, nextCodebase, nextDeliverable, first))
    } else {
      setHtmlFile('')
    }
  }

  const connect = async () => {
    const cfg = { baseUrl, token }
    saveConfig(cfg)
    setError('')
    setLoading(true)
    try {
      const list = await listCodebases(cfg)
      setCodebases(list)
      const first = list[0]?.name ?? ''
      setCodebase(first)
      setDeliverables([])
      setDeliverable('')
      setFiles([])
      setHtmlFile('')
      setHtml('')
      if (first) await loadDeliverablesFor(cfg, first)
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }

  const onCodebaseChange = async (event: ChangeEvent<HTMLSelectElement>) => {
    const next = event.target.value
    setCodebase(next)
    setError('')
    if (!next) return
    setLoading(true)
    try {
      await loadDeliverablesFor(configOf(), next)
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载交付物失败')
    } finally {
      setLoading(false)
    }
  }

  const onDeliverableChange = async (event: ChangeEvent<HTMLSelectElement>) => {
    const next = event.target.value
    setDeliverable(next)
    setError('')
    if (!codebase || !next) return
    setLoading(true)
    try {
      await loadFilesFor(configOf(), codebase, next)
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载文件失败')
    } finally {
      setLoading(false)
    }
  }

  const onHtmlFileChange = async (event: ChangeEvent<HTMLSelectElement>) => {
    const next = event.target.value
    setHtmlFile(next)
    setError('')
    if (!codebase || !deliverable || !next) {
      setHtml('')
      return
    }
    setLoading(true)
    try {
      setHtml(await fetchFileText(configOf(), codebase, deliverable, next))
    } catch (err) {
      setError(err instanceof Error ? err.message : '读取 HTML 失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <main className="previewPage">
      <h1>编程云 Lite · HTML 预览</h1>
      <section className="previewPanel">
        <label>
          服务地址
          <input
            value={baseUrl}
            onChange={(event) => setBaseUrl(event.target.value)}
            placeholder="https://api.quanttide.com/qtcloud-code"
          />
        </label>
        <label>
          访问令牌
          <input
            type="password"
            value={token}
            onChange={(event) => setToken(event.target.value)}
            placeholder="X-Qtcloud-Code-Token"
          />
        </label>
        <button type="button" onClick={connect} disabled={loading}>
          {loading ? '加载中…' : '连接并加载'}
        </button>
      </section>

      {error ? <p className="previewError">{error}</p> : null}

      <section className="previewPanel">
        <label>
          代码库
          <select value={codebase} onChange={onCodebaseChange} disabled={codebases.length === 0 || loading}>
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
          <select value={deliverable} onChange={onDeliverableChange} disabled={deliverables.length === 0 || loading}>
            {deliverables.length === 0 ? <option value="">暂无交付物</option> : null}
            {deliverables.map((item) => (
              <option key={item.id} value={item.id}>
                {item.title}（{item.status}）
              </option>
            ))}
          </select>
        </label>
        <label>
          HTML 文件
          <select value={htmlFile} onChange={onHtmlFileChange} disabled={files.length === 0 || loading}>
            {files.length === 0 ? <option value="">暂无 HTML 文件</option> : null}
            {files.map((item) => (
              <option key={item.name} value={item.name}>
                {item.name}
              </option>
            ))}
          </select>
        </label>
      </section>

      {html ? (
        <iframe
          className="previewFrame"
          title={`HTML 预览：${htmlFile}`}
          sandbox="allow-scripts"
          srcDoc={html}
        />
      ) : (
        <p className="previewHint">选择交付物中的 HTML 文件后在此渲染。</p>
      )}
    </main>
  )
}
