import { fireEvent, render, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import CodePage from './CodePage'

const responses: Record<string, { body: unknown; contentType: string }> = {
  '/codebases': {
    body: {
      codebases: [
        { id: '1', name: 'web', title: '网页生成', description: '', target: 'devops/web', created_at: '', updated_at: '' },
      ],
    },
    contentType: 'application/json',
  },
  '/codebases/web/deliverables': {
    body: {
      deliverables: [
        { id: 'dl-1', codebase: 'web', title: '落地页', summary: '', base: '', target: '', status: 'draft', created_at: '', updated_at: '' },
      ],
    },
    contentType: 'application/json',
  },
  '/codebases/web/deliverables/dl-1/files': {
    body: {
      files: [
        { name: 'index.html', size: 11, etag: 'x', updated_at: '' },
        { name: 'main.js', size: 2, etag: 'y', updated_at: '' },
      ],
    },
    contentType: 'application/json',
  },
  '/codebases/web/deliverables/dl-1/files/index.html': {
    body: '<h1>预览</h1>',
    contentType: 'text/html',
  },
  '/codebases/web/deliverables/dl-1/files/main.js': {
    body: 'console.log(1)',
    contentType: 'text/plain',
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
})

describe('编程云 Lite「代码」页', () => {
  it('加载代码库、交付物与文件，HTML 用 iframe 渲染，其他文件按文本展示', async () => {
    vi.stubGlobal('fetch', mockFetch())
    const { container } = render(
      <CodePage config={{ baseUrl: 'https://api.quanttide.com/qtcloud-code', token: 't' }} />,
    )

    await waitFor(() => {
      const frame = container.querySelector('iframe')
      expect(frame).not.toBeNull()
      expect(frame?.getAttribute('sandbox')).toBe('allow-scripts')
      expect(frame?.getAttribute('srcdoc')).toContain('<h1>预览</h1>')
    })
    expect(container.querySelectorAll('option').length).toBeGreaterThanOrEqual(3)

    const fileSelect = container.querySelectorAll('select')[2] as HTMLSelectElement
    fireEvent.change(fileSelect, { target: { value: 'main.js' } })
    await waitFor(() => {
      expect(container.querySelector('pre')?.textContent).toContain('console.log(1)')
    })
    expect(container.querySelector('iframe')).toBeNull()
  })
})
