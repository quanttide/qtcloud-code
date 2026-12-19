import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AssistantPage from './AssistantPage'

function mockFetch() {
  return vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input))
    const path = url.pathname.replace(/^\/qtcloud-code/, '')
    const method = init?.method ?? 'GET'
    if (path === '/codebases' && method === 'GET') {
      return new Response(
        JSON.stringify({
          codebases: [
            { id: '1', name: 'web', title: '网页生成', description: '', target: '', created_at: '', updated_at: '' },
          ],
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    }
    if (path === '/codebases/web/deliverables' && method === 'GET') {
      return new Response(
        JSON.stringify({
          deliverables: [
            { id: 'dl-1', codebase: 'web', title: '落地页', summary: '', base: '', target: '', status: 'draft', created_at: '', updated_at: '' },
          ],
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    }
    if (/^\/assistant\/sessions\/[^/]+\/messages$/.test(path) && method === 'POST') {
      return new Response(
        'event: token\ndata: {"text":"你好"}\n\nevent: done\ndata: {}\n\n',
        { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
      )
    }
    if (/^\/assistant\/sessions\/[^/]+\/deliverable\/changes$/.test(path) && method === 'GET') {
      return new Response(
        JSON.stringify({
          codebase: 'web',
          deliverable: 'dl-1',
          changes: [{ action: 'update', path: 'index.html', size: 12 }],
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    }
    if (/^\/assistant\/sessions\/[^/]+\/deliverable\/apply$/.test(path) && method === 'POST') {
      return new Response(
        JSON.stringify({
          codebase: 'web',
          deliverable: 'dl-1',
          applied: 1,
          changes: [{ action: 'update', path: 'index.html', size: 12 }],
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

describe('编程云 Lite「助手」页', () => {
  it('发送消息后流式展示回复，并列出与写回交付物变更', async () => {
    vi.stubGlobal('fetch', mockFetch())
    const { container } = render(
      <AssistantPage config={{ baseUrl: 'https://api.quanttide.com/qtcloud-code', token: 't' }} />,
    )

    await waitFor(() => {
      expect(screen.getByDisplayValue('网页生成（web）')).toBeTruthy()
    })
    expect(screen.getByDisplayValue('落地页（draft）')).toBeTruthy()

    fireEvent.change(screen.getByPlaceholderText('描述要生成或修改的内容'), {
      target: { value: '把标题改一下' },
    })
    fireEvent.click(screen.getByRole('button', { name: '发送' }))

    await waitFor(() => {
      expect(screen.getByText('你好')).toBeTruthy()
    })
    await waitFor(() => {
      expect(screen.getByText(/修改 index\.html/)).toBeTruthy()
    })

    fireEvent.click(screen.getByRole('button', { name: '应用到交付物' }))
    await waitFor(() => {
      expect(screen.getByText('已写回 1 个变更')).toBeTruthy()
    })
    expect(container.querySelectorAll('.message').length).toBe(2)
  })
})
