import { useEffect, useMemo, useState } from 'react'
import { AuthError, WAKING_HINT, useAuth } from 'react-quanttide-auth'
import { loadConfig, normalizeBaseUrl, saveConfig } from './api/codeClient'
import ApplicationDetailPage from './pages/ApplicationDetailPage'
import ApplicationListPage from './pages/ApplicationListPage'

type Route =
  | { page: 'list' }
  | { page: 'detail'; app: string }

function routeFromHash(): Route {
  if (typeof window === 'undefined') return { page: 'list' }
  const match = window.location.hash.match(/^#\/apps\/([^/?#]+)/)
  if (!match) return { page: 'list' }
  try {
    const app = decodeURIComponent(match[1])
    return app ? { page: 'detail', app } : { page: 'list' }
  } catch {
    return { page: 'list' }
  }
}

export default function App() {
  const auth = useAuth()
  const [route, setRoute] = useState<Route>(routeFromHash)
  const [initialPrompt, setInitialPrompt] = useState<{ app: string; prompt: string } | null>(null)
  const [savedBaseUrl, setSavedBaseUrl] = useState(() => loadConfig().baseUrl)
  const [baseUrl, setBaseUrl] = useState(savedBaseUrl)
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [loginError, setLoginError] = useState('')
  const [loggingIn, setLoggingIn] = useState(false)

  useEffect(() => {
    const onHashChange = () => setRoute(routeFromHash())
    window.addEventListener('hashchange', onHashChange)
    return () => window.removeEventListener('hashchange', onHashChange)
  }, [])

  const openList = () => {
    setInitialPrompt(null)
    setRoute({ page: 'list' })
    if (typeof window !== 'undefined') window.location.hash = '#/apps'
  }

  const openDetail = (app: string, prompt?: string) => {
    setInitialPrompt(prompt ? { app, prompt } : null)
    setRoute({ page: 'detail', app })
    if (typeof window !== 'undefined') window.location.hash = `#/apps/${encodeURIComponent(app)}`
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

  const config = useMemo(
    () => ({ baseUrl: savedBaseUrl, token: auth.token ?? '' }),
    [savedBaseUrl, auth.token],
  )

  return (
    <div className="liteApp">
      <header className="liteHeader">
        <h1>编程云 Lite</h1>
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
        {route.page === 'detail' ? (
          <ApplicationDetailPage
            config={config}
            appName={route.app}
            initialPrompt={initialPrompt?.app === route.app ? initialPrompt.prompt : undefined}
            onBack={openList}
            onInitialPromptConsumed={() => setInitialPrompt(null)}
          />
        ) : (
          <ApplicationListPage config={config} onOpenApp={openDetail} />
        )}
      </main>
    </div>
  )
}
