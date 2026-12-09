/**
 * 架构图的契约：按「应用架构」与「部署架构」两张图分开表达。
 *
 * 判据只有一条——这条关系断了，是功能挂（应用），还是发布失败（部署）。
 * 两张图各有自己的节点集合，同一节点不跨图出现：部署桶不进应用图，CDN 不进应用图。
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

export type Edge = {
  from: string
  to: string
  label: string
}

export type Column = {
  key: string
  label: string
}

export type Diagram = {
  id: string
  title: string
  /** 一句话：这张图回答什么问题 */
  question: string
  columns: Column[]
  nodes: Node[]
  edges: Edge[]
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
