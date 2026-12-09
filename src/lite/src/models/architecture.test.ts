import { describe, expect, it } from 'vitest'
import { architecture, nodesOf } from './architecture'

const qtclass = architecture('qtclass')

describe('系统构成契约', () => {
  it('qtclass 的构成图存在且三层都有部件', () => {
    expect(qtclass).toBeTruthy()
    for (const layer of ['access', 'data', 'support'] as const) {
      expect(nodesOf(qtclass!, layer).length).toBeGreaterThan(0)
    }
  })

  it('每条关系两端都能找到部件', () => {
    const ids = new Set(qtclass!.nodes.map((node) => node.id))
    for (const edge of qtclass!.edges) {
      expect(ids.has(edge.from), `未登记节点：${edge.from}`).toBe(true)
      expect(ids.has(edge.to), `未登记节点：${edge.to}`).toBe(true)
      expect(edge.label.trim().length).toBeGreaterThan(0)
    }
  })

  it('节点 id 不重复，且每个部件都有职责与技术形态', () => {
    const ids = qtclass!.nodes.map((node) => node.id)
    expect(new Set(ids).size).toBe(ids.length)
    for (const node of qtclass!.nodes) {
      expect(node.role.trim().length).toBeGreaterThan(0)
      expect(node.tech.trim().length).toBeGreaterThan(0)
    }
  })
})
