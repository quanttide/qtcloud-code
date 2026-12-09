import { describe, expect, it } from 'vitest'
import { languages, productProfile, rules } from './product'

describe('产品档案契约', () => {
  it('能力、规则、语言都非空', () => {
    expect(productProfile().capabilities.length).toBeGreaterThan(0)
    expect(productProfile().needs.length).toBeGreaterThan(0)
    expect(rules().length).toBeGreaterThan(0)
    expect(languages().length).toBeGreaterThan(0)
  })

  it('每条规则都有 id、检测方式与阈值', () => {
    for (const rule of rules()) {
      expect(rule.id.trim().length).toBeGreaterThan(0)
      expect(rule.detection.trim().length).toBeGreaterThan(0)
      expect(Boolean(rule.thresholds?.length || rule.threshold)).toBe(true)
    }
  })

  it('能力名称不重复', () => {
    const names = productProfile().capabilities.map((capability) => capability.name)
    expect(new Set(names).size).toBe(names.length)
  })
})
