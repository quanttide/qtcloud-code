import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { AuthProvider } from 'react-quanttide-auth'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from './App'

function renderApp() {
  return render(
    <AuthProvider>
      <App />
    </AuthProvider>,
  )
}

afterEach(() => {
  vi.restoreAllMocks()
  window.localStorage.clear()
  window.location.hash = ''
})

describe('编程云 Lite 页面结构', () => {
  it('默认进入「助手」页，导航可以切到「代码」页；未登录时显示身份云登录', () => {
    vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(() => {})))
    renderApp()
    expect(screen.getByRole('heading', { name: '编程云 Lite' })).toBeTruthy()
    expect(screen.getByRole('button', { name: '助手' })).toBeTruthy()
    expect(screen.getByRole('button', { name: '代码' })).toBeTruthy()
    expect(screen.getByRole('heading', { name: '助手' })).toBeTruthy()
    expect(screen.getByPlaceholderText('身份云账号')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: '代码' }))
    expect(screen.getByRole('heading', { name: '代码' })).toBeTruthy()
  })

  it('身份云登录后持有令牌；连接配置只保存服务地址', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const url = String(input)
        if (url.includes('/oauth/token')) {
          return new Response(JSON.stringify({ access_token: 'test-jwt', token_type: 'Bearer', expires_in: 3600 }), {
            status: 200,
            headers: { 'Content-Type': 'application/json' },
          })
        }
        if (url.endsWith('/userinfo')) {
          return new Response(
            JSON.stringify({ sub: 'u1', username: 'zhangguo', nickname: 'iGuo', email: '', email_verified: true, phone: '', is_active: true, updated_at: '' }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          )
        }
        return new Response(JSON.stringify({ codebases: [] }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }),
    )
    renderApp()

    fireEvent.change(screen.getByPlaceholderText('身份云账号'), { target: { value: 'zhangguo' } })
    fireEvent.change(screen.getByPlaceholderText('身份云密码'), { target: { value: 'secret' } })
    fireEvent.click(screen.getByRole('button', { name: '登录' }))

    await waitFor(() => {
      expect(window.localStorage.getItem('quanttide-auth-jwt')).toContain('test-jwt')
      expect(screen.getByRole('button', { name: '退出登录' })).toBeTruthy()
    })

    fireEvent.change(screen.getByPlaceholderText('https://api.quanttide.com/qtcloud-code'), {
      target: { value: 'https://api.example.com/qtcloud-code/' },
    })
    fireEvent.click(screen.getByRole('button', { name: '连接' }))

    const saved = window.localStorage.getItem('qtcloud-code-lite.connection')
    expect(saved).toContain('https://api.example.com/qtcloud-code')
    expect(saved).not.toContain('test-jwt')
  })
})
