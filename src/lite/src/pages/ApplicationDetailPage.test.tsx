import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import ApplicationDetailPage from './ApplicationDetailPage'
import type { ConnectionConfig } from '../api/codeClient'

const config: ConnectionConfig = { baseUrl: 'https://api.quanttide.com/qtcloud-code', token: 't' }

function appJson() {
  return {
    name: 'class-manager',
    title: '班级管理',
    description: '管理班级',
    codebase: 'class-manager',
    status: 'draft',
    preview_url: '',
    access_url: '',
    created_at: '2026-12-29T10:00:00Z',
    updated_at: '2026-12-29T10:00:00Z',
  }
}

function mockFetch() {
  return vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input))
    const path = url.pathname.replace(/^\/qtcloud-code/, '')
    const method = init?.method ?? 'GET'
    if (path === '/applications/class-manager' && method === 'GET') {
      return new Response(JSON.stringify(appJson()), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }
    if (/^\/assistant\/sessions\/[^/]+\/messages$/.test(path) && method === 'POST') {
      return new Response(
        'event: token\ndata: {"text":"好的"}\n\nevent: done\ndata: {}\n\n',
        { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
      )
    }
    if (/^\/assistant\/sessions\/[^/]+\/codebase\/changes$/.test(path) && method === 'GET') {
      return new Response(
        JSON.stringify({
          codebase: 'class-manager',
          changes: [{ action: 'update', path: 'index.html', size: 12 }],
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    }
    if (/^\/assistant\/sessions\/[^/]+\/codebase\/apply$/.test(path) && method === 'POST') {
      return new Response(
        JSON.stringify({
          codebase: 'class-manager',
          applied: 1,
          changes: [{ action: 'update', path: 'index.html', size: 12 }],
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    }
    if (path === '/applications/class-manager/run' && method === 'POST') {
      return new Response(
        JSON.stringify({ app: 'class-manager', preview_url: 'https://apps.example/preview/class-manager/' }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    }
    if (path === '/applications/class-manager/publish' && method === 'POST') {
      return new Response(
        JSON.stringify({
          app: 'class-manager',
          version: 'v1',
          url: 'https://apps.example/a/class-manager/',
          published_at: '2026-12-29T10:00:00Z',
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    }
    if (/^\/assistant\/sessions\/[^/]+$/.test(path) && method === 'DELETE') {
      return new Response(null, { status: 204 })
    }
    return new Response('missing', { status: 404 })
  })
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('应用详情页', () => {
  it('对话写回、运行预览并发布', async () => {
    const fetchMock = mockFetch()
    vi.stubGlobal('fetch', fetchMock)
    const { container } = render(
      <ApplicationDetailPage config={config} appName="class-manager" onBack={vi.fn()} />,
    )

    await waitFor(() => {
      expect(screen.getByRole('heading', { name: '班级管理' })).toBeTruthy()
    })

    fireEvent.change(screen.getByPlaceholderText('描述要生成或修改的内容'), {
      target: { value: '把标题改一下' },
    })
    fireEvent.click(screen.getByRole('button', { name: '发送' }))

    await waitFor(() => {
      expect(screen.getByText('好的')).toBeTruthy()
    })
    await waitFor(() => {
      expect(screen.getByText(/修改 index\.html/)).toBeTruthy()
    })
    		const messageCall = fetchMock.mock.calls.find(([url]) =>
      String(url).includes('/assistant/sessions/') && String(url).endsWith('/messages'),
    )
    expect(messageCall).toBeTruthy()
    if (!messageCall) throw new Error('缺少消息请求')
    const messageBody = JSON.parse(String((messageCall[1] as RequestInit).body))
    expect(messageBody).toEqual({ message: '把标题改一下', codebase: 'class-manager' })
    expect(container.querySelectorAll('.message').length).toBe(2)

    fireEvent.click(screen.getByRole('button', { name: '写回应用' }))
    await waitFor(() => {
      expect(screen.getByText('已写回 1 个变更')).toBeTruthy()
    })
    		const applyCall = fetchMock.mock.calls.find(([url]) =>
      String(url).includes('/assistant/sessions/') && String(url).endsWith('/codebase/apply'),
    )
    if (!applyCall) throw new Error('缺少写回请求')
    expect(JSON.parse(String((applyCall[1] as RequestInit).body))).toEqual({
      codebase: 'class-manager',
    })

    fireEvent.click(screen.getByRole('button', { name: '运行预览' }))
    await waitFor(() => {
      const frame = screen.getByTitle('应用预览') as HTMLIFrameElement
      expect(frame.getAttribute('src')).toBe('https://apps.example/preview/class-manager/')
    })

    fireEvent.click(screen.getByRole('button', { name: '发布当前版本' }))
    await waitFor(() => {
      expect(screen.getByText(/已发布 v1/)).toBeTruthy()
    })
    const link = screen.getByRole('link', { name: 'https://apps.example/a/class-manager/' })
    expect(link.getAttribute('href')).toBe('https://apps.example/a/class-manager/')
  })

  it('创建后自动发送首条需求', async () => {
    const fetchMock = mockFetch()
    vi.stubGlobal('fetch', fetchMock)
    const onConsumed = vi.fn()
    render(
      <ApplicationDetailPage
        config={config}
        appName="class-manager"
        initialPrompt="做一个班级管理应用"
        onBack={vi.fn()}
        onInitialPromptConsumed={onConsumed}
      />,
    )
    await waitFor(() => {
      expect(screen.getByText('好的')).toBeTruthy()
    })
    expect(onConsumed).toHaveBeenCalled()
    		const messageCall = fetchMock.mock.calls.find(([url]) => String(url).endsWith('/messages'))
    if (!messageCall) throw new Error('缺少消息请求')
    expect(JSON.parse(String((messageCall[1] as RequestInit).body))).toEqual({
      message: '做一个班级管理应用',
      codebase: 'class-manager',
    })
  })

  it('应用不存在时展示本地化错误', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(JSON.stringify({ error: { code: 'not_found', message: '应用不存在' } }), {
        status: 404,
        headers: { 'Content-Type': 'application/json' },
      })),
    )
    render(<ApplicationDetailPage config={config} appName="missing" onBack={vi.fn()} />)
    await waitFor(() => {
      expect(screen.getByText('目标不存在或已下线')).toBeTruthy()
    })
  })
})
