import { describe, expect, it } from 'vitest'
import { architecture, nodesIn } from './architecture'

const target = architecture('provider')!

describe('架构图契约（分层 + 分区）', () => {
  it('只有一张图，四层，层序即依赖方向', () => {
    expect(target.diagrams.map((diagram) => diagram.id)).toEqual(['provider'])
    const diagram = target.diagrams[0]
    expect(diagram.columns.map((column) => column.key)).toEqual(['clients', 'entry', 'core', 'platform'])
  })

  it('客户端按产品线分成四组，组的成员都在调用方层', () => {
    const diagram = target.diagrams[0]
    const groups = diagram.groups ?? []
    expect(groups.map((group) => group.id)).toEqual([
      'group-qtclass',
      'group-qtdata',
      'group-qtcloud',
      'group-qtconsult',
    ])
    for (const group of groups) {
      expect(group.members.length).toBeGreaterThan(0)
      for (const id of group.members) {
        const node = diagram.nodes.find((candidate) => candidate.id === id)
        expect(node, `${group.id} 的成员 ${id} 未登记`).toBeTruthy()
        expect(node!.column).toBe('clients')
      }
    }
  })

  it('每层都有节点，id 不重复，节点的列都在 columns 里', () => {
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

  it('业务 provider 四个（四条线各一），平台 provider 在更底层', () => {
    const diagram = target.diagrams[0]
    expect(nodesIn(diagram, 'core').map((node) => node.id)).toEqual([
      'class-provider',
      'data-provider',
      'cloud-provider',
      'consult-provider',
    ])
    expect(nodesIn(diagram, 'platform').map((node) => node.id)).toEqual(['platform-auth'])
  })

  it('不画存储：OSS 这类依赖已从图中去掉', () => {
    const diagram = target.diagrams[0]
    const names = diagram.nodes.map((node) => node.name).join(' ')
    expect(names).not.toContain('OSS')
  })

  it('每个节点都有中文名与一句通俗解释，不写自造的组件名', () => {
    const diagram = target.diagrams[0]
    for (const node of diagram.nodes) {
      expect(node.detail?.trim(), `${node.id} 缺通俗解释`).toBeTruthy()
      expect(node.name, `${node.id} 是自造名`).not.toContain('qtcloud-x-provider')
    }
  })
})
