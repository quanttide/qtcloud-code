import { describe, expect, it } from 'vitest'
import { architecture, nodesIn } from './architecture'

const qtclass = architecture('qtclass')!

describe('架构图契约（两张）', () => {
  it('应用架构与部署架构都在，各有列与节点', () => {
    expect(qtclass.diagrams.map((diagram) => diagram.id)).toEqual(['app', 'deploy'])
    for (const diagram of qtclass.diagrams) {
      expect(diagram.title.trim().length).toBeGreaterThan(0)
      expect(diagram.question.trim().length).toBeGreaterThan(0)
      expect(diagram.columns.length).toBeGreaterThan(0)
      expect(diagram.nodes.length).toBeGreaterThan(0)
    }
  })

  it('每张图的关系两端都在同一张图里', () => {
    for (const diagram of qtclass.diagrams) {
      const ids = new Set(diagram.nodes.map((node) => node.id))
      for (const edge of diagram.edges) {
        expect(ids.has(edge.from), `${diagram.id}: 未登记节点 ${edge.from}`).toBe(true)
        expect(ids.has(edge.to), `${diagram.id}: 未登记节点 ${edge.to}`).toBe(true)
        expect(edge.label.trim().length).toBeGreaterThan(0)
      }
    }
  })

  it('节点的列都在 columns 里，id 不重复', () => {
    for (const diagram of qtclass.diagrams) {
      const keys = new Set(diagram.columns.map((column) => column.key))
      const ids = diagram.nodes.map((node) => node.id)
      expect(new Set(ids).size).toBe(ids.length)
      for (const node of diagram.nodes) {
        expect(keys.has(node.column), `${diagram.id}: ${node.id} 的列未登记`).toBe(true)
        expect(node.name.trim().length).toBeGreaterThan(0)
      }
      for (const column of diagram.columns) {
        expect(nodesIn(diagram, column.key).length).toBeGreaterThan(0)
      }
    }
  })
})
