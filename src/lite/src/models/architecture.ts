/**
 * 系统构成图的契约：分层节点 + 调用关系。
 *
 * 一个系统的构成用两层数据表达——节点（谁在哪一层、干什么、跑在哪）与
 * 关系（谁调用谁、调用什么）。页面只认这个形状，换系统换数据文件即可。
 */
export type Layer = 'access' | 'data' | 'support'

export type Node = {
  id: string
  layer: Layer
  name: string
  /** 它在这套系统里承担什么 */
  role: string
  /** 技术形态或部署形态 */
  tech: string
  /** 对外地址或入口（没有就省略） */
  endpoint?: string
  /** 它的输入从哪来 */
  reads?: string
  /** 部署触发（tag 前缀与目标资源） */
  deploy?: string
  /** 图上放不下、但清单里要给全的细节（如接口清单） */
  detail?: string
}

export type Edge = {
  from: string
  to: string
  label: string
}

export type Architecture = {
  /** 系统标识（用于按 id 取用，等于数据文件名） */
  system: string
  /** 展示名 */
  title: string
  asOf: string
  summary: string
  nodes: Node[]
  edges: Edge[]
  /** 明确不在依赖范围内的相邻系统，避免看图的人自己脑补 */
  outOfScope: string[]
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

export function nodesOf(target: Architecture, layer: Layer): Node[] {
  return target.nodes.filter((node) => node.layer === layer)
}
