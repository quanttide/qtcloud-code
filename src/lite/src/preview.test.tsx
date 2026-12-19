import { fireEvent, render, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import PreviewPage from './pages/PreviewPage'

const responses: Record<string, { body: unknown; contentType: string }> = {
  '/codebases': {
    body: { codebases: [{ id: '1', name: 'web', title: '网页生成', description: '', target: 'devops/web', created_at: '', updated_at: '' }] },
    contentType: 'application/json',
  },
  '/codebases/web/deliverables': {
    body: { deliverables: [{ id: 'dl-1', codebase: 'web', title: '落地页', summary: '', base: '', target: '', status: 'draft', created_at: '', updated_at: '' }] },
    contentType: 'application/json',
  },
  '/codebases/web/deliverables/dl-1/files': {
    body: { files: [{ name: 'index.html', size: 11, etag: 'x', updated_at: '' }, { name: 'main.js', size: 2, etag: 'y', updated_at: '' }] },
    contentType: 'application/json',
  },
  '/codebases/web/deliverables/dl-1/files/index.html': {
    body: '<h1>预览</h1>',
    contentType: 'text/html',
  },
}

function mockFetch() {
  return vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input))
    const path = url.pathname.replace(/^\/qtcloud-code/, '')
    const entry = responses[path]
    if (!entry) return new Response('missing', { status: 404 })
    const body = typeof entry.body === 'string' ? entry.body : JSON.stringify(entry.body)
    return new Response(body, { status: 200, headers: { 'Content-Type': entry.contentType } })
  })
}

afterEach(() => {
  vi.restoreAllMocks()
  window.localStorage.clear()
})

describe('编程云 Lite HTML 预览', () => {
  it('连接后加载代码库、交付物与 HTML 文件，并用 iframe 渲染', async () => {
    vi.stubGlobal('fetch', mockFetch())
    const { container, getByPlaceholderText, getByRole } = render(<PreviewPage />)

    fireEvent.change(getByPlaceholderText('X-Qtcloud-Code-Token'), { target: { value: 'test-token' } })
    fireEvent.click(getByRole('button', { name: '连接并加载' }))

    await waitFor(() => {
      const frame = container.querySelector('iframe')
      expect(frame).not.toBeNull()
      expect(frame?.getAttribute('sandbox')).toBe('allow-scripts')
      expect(frame?.getAttribute('srcdoc')).toContain('<h1>预览</h1>')
    })
    expect(container.querySelectorAll('option').length).toBeGreaterThanOrEqual(3)
  })
})
