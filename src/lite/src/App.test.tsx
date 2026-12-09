import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { architecture } from './models/architecture'

const qtclass = architecture('qtclass')!

describe('编程云 Lite（两张图，没有别的文字）', () => {
  it('应用架构与部署架构各一张图', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('svg[role="img"]').length).toBe(2)
    const titles = Array.from(container.querySelectorAll('.diagramTitle')).map((node) => node.textContent)
    expect(titles).toEqual(['应用架构', '部署架构'])
  })

  it('两张图的节点与关系数各自对得上', () => {
    const { container } = render(<App />)
    const expectedNodes = qtclass.diagrams.reduce((sum, diagram) => sum + diagram.nodes.length, 0)
    const expectedEdges = qtclass.diagrams.reduce((sum, diagram) => sum + diagram.edges.length, 0)
    expect(container.querySelectorAll('.node').length).toBe(expectedNodes)
    expect(container.querySelectorAll('.edge').length).toBe(expectedEdges)
  })

  it('部署桶与 CDN 不出现在应用架构图里', () => {
    const [appDiagram] = qtclass.diagrams
    const ids = appDiagram.nodes.map((node) => node.id)
    const names = appDiagram.nodes.map((node) => node.name).join(' ')
    expect(names).not.toContain('桶 qtclass-')
    expect(names).not.toContain('CDN')
    expect(ids).not.toContain('cdn')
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
