import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from './App'

afterEach(() => {
  vi.restoreAllMocks()
  window.localStorage.clear()
  window.location.hash = ''
})

describe('编程云 Lite 页面结构', () => {
  it('默认进入「助手」页，导航可以切到「代码」页', () => {
    vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(() => {})))
    render(<App />)
    expect(screen.getByRole('heading', { name: '编程云 Lite' })).toBeTruthy()
    expect(screen.getByRole('button', { name: '助手' })).toBeTruthy()
    expect(screen.getByRole('button', { name: '代码' })).toBeTruthy()
    expect(screen.getByRole('heading', { name: '助手' })).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: '代码' }))
    expect(screen.getByRole('heading', { name: '代码' })).toBeTruthy()
  })

  it('连接配置保存到本地并回填服务地址', () => {
    vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(() => {})))
    render(<App />)
    fireEvent.change(screen.getByPlaceholderText('X-Qtcloud-Code-Token'), {
      target: { value: ' test-token ' },
    })
    fireEvent.click(screen.getByRole('button', { name: '连接' }))

    const saved = window.localStorage.getItem('qtcloud-code-lite.connection')
    expect(saved).toContain('test-token')
  })
})
