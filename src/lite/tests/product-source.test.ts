import { existsSync, readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import { languages, productProfile, rules } from '../src/models/product'

/**
 * 文案不改写：页面上的每条能力、规则、语言、需求都必须在本仓产品档案（YAML 正本）里逐字出现。
 * 正本不在时整组跳过。
 */
const PRODUCT_ROOT = resolve(process.cwd(), '../../.quanttide/product')

const available = existsSync(PRODUCT_ROOT)

describe.skipIf(!available)('内容与产品档案一致', () => {
  const profileYaml = available ? readFileSync(resolve(PRODUCT_ROOT, 'product-profile.yaml'), 'utf8') : ''
  const featuresYaml = available ? readFileSync(resolve(PRODUCT_ROOT, 'product-features.yaml'), 'utf8') : ''

  it('产品名、描述与能力来自 product-profile.yaml', () => {
    const profile = productProfile()
    expect(profileYaml).toContain(profile.name)
    expect(profileYaml).toContain(profile.description)
    for (const capability of profile.capabilities) {
      expect(profileYaml, capability.name).toContain(capability.name)
      expect(profileYaml, capability.description).toContain(capability.description)
    }
  })

  it('需求对照来自 product-profile.yaml', () => {
    for (const need of productProfile().needs) {
      expect(profileYaml, need.need).toContain(need.problem)
      expect(profileYaml, need.need).toContain(need.solution)
    }
  })

  it('规则与语言来自 product-features.yaml', () => {
    for (const rule of rules()) {
      expect(featuresYaml, rule.id).toContain(`id: ${rule.id}`)
      expect(featuresYaml, rule.id).toContain(rule.detection)
    }
    for (const language of languages()) {
      expect(featuresYaml, language.name).toContain(`name: ${language.name}`)
      expect(featuresYaml, language.parser).toContain(language.parser)
    }
  })
})
