import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import ApplicationListPage from './ApplicationListPage'
import type { ConnectionConfig } from '../api/codeClient'

const config: ConnectionConfig = { baseUrl: 'https://api.quanttide.com/qtcloud-code', token: 't' }

function appJson(overrides: Record<string, unknown>) {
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
    ...overrides,
  }
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('应用列表页', () => {
  it('列出应用、状态与访问链接，点击打开应用', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const url = String(input)
        if (url.endsWith('/applications')) {
          return new Response(
            JSON.stringify({
              applications: [
                appJson({}),
                appJson({
                  name: 'report',
                  title: '报表',
                  codebase: 'report',
                  status: 'published',
                  access_url: 'https://apps.example/a/report/',
                }),
              ],
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          )
        }
        return new Response('missing', { status: 404 })
      }),
    )
    const onOpenApp = vi.fn()
    render(<ApplicationListPage config={config} onOpenApp={onOpenApp} />)

    await waitFor(() => {
      expect(screen.getByText('班级管理')).toBeTruthy()
      expect(screen.getByText('报表')).toBeTruthy()
    })
    expect(screen.getByText('草稿')).toBeTruthy()
    expect(screen.getByText('已发布')).toBeTruthy()
    const link = screen.getByRole('link', { name: '访问链接' })
    expect(link.getAttribute('href')).toBe('https://apps.example/a/report/')

    const openButtons = screen.getAllByRole('button', { name: '打开应用' })
    fireEvent.click(openButtons[0])
    expect(onOpenApp).toHaveBeenCalledWith('class-manager')
  })

  it('空态下创建应用并向详情传递首条需求', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method ?? 'GET'
      if (url.endsWith('/applications') && method === 'GET') {
        return new Response(JSON.stringify({ applications: [] }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      if (url.endsWith('/applications') && method === 'POST') {
        const body = JSON.parse(String(init?.body ?? '{}')) as Record<string, string>
        return new Response(
          JSON.stringify(
            appJson({
              name: body.name,
              title: body.title,
              description: body.description ?? '',
              codebase: body.name,
            }),
          ),
          { status: 201, headers: { 'Content-Type': 'application/json' } },
        )
      }
      return new Response('missing', { status: 404 })
    })
    vi.stubGlobal('fetch', fetchMock)
    const onOpenApp = vi.fn()
    render(<ApplicationListPage config={config} onOpenApp={onOpenApp} />)

    await waitFor(() => {
      expect(screen.getByText('还没有应用')).toBeTruthy()
    })
    fireEvent.click(screen.getByRole('button', { name: '创建第一个应用' }))
    fireEvent.change(screen.getByLabelText('应用标识'), { target: { value: 'class-manager' } })
    fireEvent.change(screen.getByLabelText('标题'), { target: { value: '班级管理' } })
    fireEvent.change(screen.getByLabelText('说明'), { target: { value: '管理班级' } })
    fireEvent.change(screen.getByLabelText('首条需求'), {
      target: { value: '做一个班级管理应用' },
    })
    fireEvent.click(screen.getByRole('button', { name: '创建并生成' }))

    await waitFor(() => {
      expect(onOpenApp).toHaveBeenCalledWith('class-manager', '做一个班级管理应用')
    })
    	const postCall = fetchMock.mock.calls.find(
      ([, init]) => (init as RequestInit | undefined)?.method === 'POST',
    )
    expect(postCall).toBeTruthy()
    if (!postCall) throw new Error('缺少 POST 请求')
    const posted = JSON.parse(String((postCall[1] as RequestInit).body))
    expect(posted).toEqual({
      name: 'class-manager',
      title: '班级管理',
      description: '管理班级',
    })
  })

  it('登录过期时给出本地化错误提示', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(JSON.stringify({ error: { code: 'unauthorized', message: 'invalid' } }), {
        status: 401,
        headers: { 'Content-Type': 'application/json' },
      })),
    )
    render(<ApplicationListPage config={config} onOpenApp={vi.fn()} />)
    await waitFor(() => {
      expect(screen.getByText('登录已过期，请重新登录')).toBeTruthy()
    })
  })
})
