import { describe, expect, it } from 'vitest'
import { architecture, nodesIn } from './architecture'

const target = architecture('qtclass')!

describe('架构图契约（分层表达）', () => {
  it('只有一张图，标题点名 provider，列顺序即依赖方向', () => {
    expect(target.diagrams.map((diagram) => diagram.id)).toEqual(['provider'])
    const diagram = target.diagrams[0]
    expect(diagram.title).toContain('qtclass-provider')
    expect(diagram.columns.map((column) => column.key)).toEqual(['clients', 'entry', 'core', 'deps'])
  })

  it('每层都有节点，节点的列都在 columns 里，id 不重复', () => {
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

  it('provider 在核心层，调用方在三端并列', () => {
    const diagram = target.diagrams[0]
    expect(diagram.nodes.find((node) => node.id === 'provider')?.column).toBe('core')
    expect(nodesIn(diagram, 'clients').map((node) => node.id)).toEqual(['lite', 'studio', 'cli'])
  })
})
