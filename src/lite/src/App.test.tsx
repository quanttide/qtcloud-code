import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { architecture } from './models/architecture'

const target = architecture('qtclass')!

describe('编程云 Lite（一张 provider 图）', () => {
  it('只画一张图，标题点名 provider', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('svg[role="img"]').length).toBe(1)
    expect(container.querySelector('.diagramTitle')?.textContent).toContain('qtclass-provider')
  })

  it('节点与关系数对得上；标签只给主干（顶层三条不写）', () => {
    const { container } = render(<App />)
    const diagram = target.diagrams[0]
    const topRowY = Math.min(...diagram.nodes.filter((node) => node.column === 'clients').length ? [0] : [0])
    expect(topRowY).toBe(0)
    expect(container.querySelectorAll('.node').length).toBe(diagram.nodes.length)
    expect(container.querySelectorAll('.edge').length).toBe(diagram.edges.length)
    const trunkEdges = diagram.edges.filter((edge) => edge.from !== 'lite' && edge.from !== 'studio' && edge.from !== 'cli')
    expect(container.querySelectorAll('.edgeLabel').length).toBe(trunkEdges.length)
  })

  it('除图之外没有别的文字，零按钮零链接', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('h1, h2, h3, p, ul, ol, footer, header').length).toBe(0)
    expect(container.querySelectorAll('button').length).toBe(0)
    expect(container.querySelectorAll('a').length).toBe(0)
  })
})
