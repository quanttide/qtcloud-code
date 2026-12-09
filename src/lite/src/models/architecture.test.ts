import { describe, expect, it } from 'vitest'
import { architecture, nodesIn } from './architecture'

const target = architecture('qtclass')!

describe('架构图契约（单张，围绕 provider）', () => {
  it('只有一张图，且以 provider 为中心', () => {
    expect(target.diagrams.map((diagram) => diagram.id)).toEqual(['provider'])
    const diagram = target.diagrams[0]
    expect(diagram.title).toContain('qtclass-provider')
    expect(diagram.question.trim().length).toBeGreaterThan(0)
    expect(diagram.nodes.some((node) => node.id === 'provider')).toBe(true)
  })

  it('每条关系两端都在图里，且带标签', () => {
    const diagram = target.diagrams[0]
    const ids = new Set(diagram.nodes.map((node) => node.id))
    for (const edge of diagram.edges) {
      expect(ids.has(edge.from), `未登记节点 ${edge.from}`).toBe(true)
      expect(ids.has(edge.to), `未登记节点 ${edge.to}`).toBe(true)
      expect(edge.label.trim().length).toBeGreaterThan(0)
    }
  })

  it('节点的列都在 columns 里、id 不重复、每列都有节点', () => {
    const diagram = target.diagrams[0]
    const keys = new Set(diagram.columns.map((column) => column.key))
    const ids = diagram.nodes.map((node) => node.id)
    expect(new Set(ids).size).toBe(ids.length)
    for (const node of diagram.nodes) {
      expect(keys.has(node.column), `${node.id} 的列未登记`).toBe(true)
      expect(node.name.trim().length).toBeGreaterThan(0)
    }
    for (const column of diagram.columns) {
      expect(nodesIn(diagram, column.key).length).toBeGreaterThan(0)
    }
  })

  it('provider 的直接关系只有三种：上游网关、下游存储与身份', () => {
    const diagram = target.diagrams[0]
    const outgoing = diagram.edges
      .filter((edge) => edge.from === 'provider')
      .map((edge) => edge.to)
      .sort()
    const incoming = diagram.edges
      .filter((edge) => edge.to === 'provider')
      .map((edge) => edge.from)
      .sort()
    expect(outgoing).toEqual(['auth', 'content'])
    expect(incoming).toEqual(['gateway'])
  })
})
