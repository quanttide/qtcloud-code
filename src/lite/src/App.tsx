import { useEffect, useState } from 'react'
import { loadConfig, normalizeBaseUrl, saveConfig } from './api/codeClient'
import type { ConnectionConfig } from './api/codeClient'
import AssistantPage from './pages/AssistantPage'
import CodePage from './pages/CodePage'

export type PageKey = 'assistant' | 'code'

function pageFromHash(): PageKey {
  if (typeof window === 'undefined') return 'assistant'
  return window.location.hash.startsWith('#code') ? 'code' : 'assistant'
}

export default function App() {
  const [page, setPage] = useState<PageKey>(pageFromHash)
  const [config, setConfig] = useState<ConnectionConfig>(() => loadConfig())
  const [baseUrl, setBaseUrl] = useState(config.baseUrl)
  const [token, setToken] = useState(config.token)

  useEffect(() => {
    const onHashChange = () => setPage(pageFromHash())
    window.addEventListener('hashchange', onHashChange)
    return () => window.removeEventListener('hashchange', onHashChange)
  }, [])

  const navigate = (next: PageKey) => {
    setPage(next)
    if (typeof window !== 'undefined') window.location.hash = `#${next}`
  }

  const connect = () => {
    const next: ConnectionConfig = {
      baseUrl: normalizeBaseUrl(baseUrl),
      token: token.trim(),
    }
    saveConfig(next)
    setConfig(next)
    setBaseUrl(next.baseUrl)
    setToken(next.token)
  }

  return (
    <div className="liteApp">
      <header className="liteHeader">
        <h1>编程云 Lite</h1>
        <nav className="liteNav" aria-label="主导航">
          <button
            type="button"
            className={page === 'assistant' ? 'navItem navItem--active' : 'navItem'}
            aria-current={page === 'assistant' ? 'page' : undefined}
            onClick={() => navigate('assistant')}
          >
            助手
          </button>
          <button
            type="button"
            className={page === 'code' ? 'navItem navItem--active' : 'navItem'}
            aria-current={page === 'code' ? 'page' : undefined}
            onClick={() => navigate('code')}
          >
            代码
          </button>
        </nav>
      </header>

      <section className="connectionBar" aria-label="连接配置">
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
        <button type="button" onClick={connect}>
          连接
        </button>
      </section>

      <main className="liteMain">
        {page === 'assistant' ? <AssistantPage config={config} /> : <CodePage config={config} />}
      </main>
    </div>
  )
}
