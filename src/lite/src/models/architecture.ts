/**
 * 架构图的契约：按「应用架构」与「部署架构」两张图分开表达。
 *
 * 只靠分层表达：一层一行，层序即依赖方向，层内不画连线。
 */
export type Style = 'solid' | 'accent' | 'dashed'

export type Node = {
  id: string
  /** 所属列（对应 Diagram.columns 的 key） */
  column: string
  name: string
  /** 图上的第二行：入口、技术形态或触发写法 */
  meta?: string
  style?: Style
  /** 不画在图上、留给清单的细节 */
  detail?: string
}

export type Column = {
  key: string
  label: string
}

export type Group = {
  id: string
  label: string
  /** 该组包含的节点 id（必须属于同一列） */
  members: string[]
}

export type Diagram = {
  id: string
  title: string
  /** 一句话：这张图回答什么问题 */
  question: string
  columns: Column[]
  nodes: Node[]
  /** 层内的虚线分区：把同一层里的节点按产品线分组 */
  groups?: Group[]
}

export type Architecture = {
  /** 系统标识（等于数据文件名） */
  system: string
  /** 展示名 */
  title: string
  asOf: string
  diagrams: Diagram[]
}

const modules = import.meta.glob<Architecture>('/data/architecture/*.ts', {
  eager: true,
  import: 'default',
})

export function architectures(): Architecture[] {
  return Object.keys(modules)
    .sort()
    .map((path) => modules[path])
}

export function architecture(id: string): Architecture | undefined {
  return architectures().find((candidate) => candidate.system === id)
}

export function nodesIn(diagram: Diagram, column: string): Node[] {
  return diagram.nodes.filter((node) => node.column === column)
}
