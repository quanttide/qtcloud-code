import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { architecture } from './models/architecture'

describe('编程云 Lite（只有一张图）', () => {
  it('页面上有一张可访问的构成图，节点数与数据一致', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('svg[role="img"]').length).toBe(1)
    const nodes = architecture('qtclass')!.nodes.length
    expect(container.querySelectorAll('.node').length).toBe(nodes)
    expect(container.querySelectorAll('.edge').length).toBe(architecture('qtclass')!.edges.length)
  })

  it('除图之外没有别的文字：零标题、零段落、零列表', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('h1, h2, h3, p, ul, ol, footer, header').length).toBe(0)
  })

  it('只读：零按钮、零链接', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('button').length).toBe(0)
    expect(container.querySelectorAll('a').length).toBe(0)
  })
})
