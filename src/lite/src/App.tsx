import { useEffect, useState } from 'react'
import { AuthError, WAKING_HINT, useAuth } from 'react-quanttide-auth'
import { loadConfig, normalizeBaseUrl, saveConfig } from './api/codeClient'
import AssistantPage from './pages/AssistantPage'
import CodePage from './pages/CodePage'

export type PageKey = 'assistant' | 'code'

function pageFromHash(): PageKey {
  if (typeof window === 'undefined') return 'assistant'
  return window.location.hash.startsWith('#code') ? 'code' : 'assistant'
}

export default function App() {
  const auth = useAuth()
  const [page, setPage] = useState<PageKey>(pageFromHash)
  const [savedBaseUrl, setSavedBaseUrl] = useState(() => loadConfig().baseUrl)
  const [baseUrl, setBaseUrl] = useState(savedBaseUrl)
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [loginError, setLoginError] = useState('')
  const [loggingIn, setLoggingIn] = useState(false)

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
    const nextBaseUrl = normalizeBaseUrl(baseUrl)
    saveConfig({ baseUrl: nextBaseUrl, token: '' })
    setSavedBaseUrl(nextBaseUrl)
    setBaseUrl(nextBaseUrl)
  }

  const login = async () => {
    setLoggingIn(true)
    setLoginError('')
    try {
      await auth.login(username.trim(), password)
      setPassword('')
    } catch (err) {
      if (err instanceof AuthError) {
        setLoginError(err.waking ? WAKING_HINT : err.message)
      } else {
        setLoginError('登录失败，请稍后重试')
      }
    } finally {
      setLoggingIn(false)
    }
  }

  const config = { baseUrl: savedBaseUrl, token: auth.token ?? '' }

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
        <button type="button" onClick={connect}>
          连接
        </button>
      </section>

      {auth.token ? (
        <section className="connectionBar" aria-label="登录状态">
          <span>已登录身份云{auth.info?.nickname || auth.info?.username ? `：${auth.info?.nickname || auth.info?.username}` : ''}</span>
          <button type="button" onClick={() => auth.logout()}>
            退出登录
          </button>
        </section>
      ) : (
        <section className="connectionBar" aria-label="身份云登录">
          <label>
            账号
            <input
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              placeholder="身份云账号"
            />
          </label>
          <label>
            密码
            <input
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="身份云密码"
            />
          </label>
          <button type="button" disabled={loggingIn} onClick={login}>
            {loggingIn ? '登录中…' : '登录'}
          </button>
          {loginError ? <span role="alert">{loginError}</span> : null}
        </section>
      )}

      <main className="liteMain">
        {page === 'assistant' ? <AssistantPage config={config} /> : <CodePage config={config} />}
      </main>
    </div>
  )
}
