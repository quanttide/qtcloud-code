/**
 * 编程云产品档案的契约：能力、规则、支持语言、需求对照。
 *
 * 形状固定在这里，内容放 data/product/ 下一文件一对象；页面只认这个形状。
 * 文案正本在仓内 .quanttide/product/*.yaml，页面不改写，改文案先改 YAML。
 */
export type Capability = {
  name: string
  description: string
}

export type Rule = {
  id: string
  detection: string
  /** 三级阈值（MUST/SHOULD/MAY 的门槛数值） */
  thresholds?: number[]
  /** 单档阈值（不带数值区间时用） */
  threshold?: string
}

export type Language = {
  name: string
  parser: string
  ext: string
}

export type Need = {
  need: string
  problem: string
  solution: string
}

export type ProductProfile = {
  name: string
  description: string
  version: string
  capabilities: Capability[]
  needs: Need[]
}

const modules = import.meta.glob<unknown>('/data/product/*.ts', {
  eager: true,
  import: 'default',
})

function loaded<T>(key: string): T {
  const path = Object.keys(modules).find((candidate) => candidate.includes(`/${key}.ts`))
  if (!path) throw new Error(`产品档案缺文件：data/product/${key}.ts`)
  return modules[path] as T
}

export const productProfile = (): ProductProfile => loaded<ProductProfile>('profile')
export const rules = (): Rule[] => loaded<Rule[]>('rules')
export const languages = (): Language[] => loaded<Language[]>('languages')
