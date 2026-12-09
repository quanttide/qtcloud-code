import { existsSync, readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import { architecture } from '../src/models/architecture'

/**
 * 事实不改写：域名要在 qtclass 仓的 deploy workflow 里出现，接口路径与桶名要在 provider README 里出现。
 * qtclass 仓的工作副本不在时整组跳过。
 */
const QTCLASS_ROOT = resolve(process.cwd(), '../../../../../../defaults/quanttide-tech/apps/qtclass')
const QTCLOUD_ROOT = resolve(process.cwd(), '../../../../../../defaults/quanttide-tech/apps/qtcloud')
const QTCONSULT_ROOT = resolve(process.cwd(), '../../../../../../defaults/quanttide-tech/apps/qtconsult')
const available = existsSync(QTCLASS_ROOT)

function read(relative: string): string {
  return readFileSync(resolve(QTCLASS_ROOT, relative), 'utf8')
}

function readFrom(root: string, relative: string): string {
  return readFileSync(resolve(root, relative), 'utf8')
}

describe.skipIf(!available)('系统构成与 qtclass 仓一致', () => {
  const workflows = available
    ? ['deploy-lite.yml', 'deploy-site.yml', 'deploy-studio.yml']
        .map((name) => read(`.github/workflows/${name}`))
        .join('\n')
    : ''
  const providerReadme = available ? read('src/provider/README.md') : ''

  it('端位域名在工作流里出现', () => {
    for (const domain of ['class.quanttide.com', 'lite.class.quanttide.com', 'studio.class.quanttide.com']) {
      expect(workflows, domain).toContain(domain)
    }
  })

  it('provider 的接口路径来自 README', () => {
    for (const path of ['/courses', '/cohorts', '/content', '/me', '/healthz']) {
      expect(providerReadme, path).toContain(path)
    }
  })

  it('内容源与桶名来自 README', () => {
    expect(providerReadme).toContain('qtclass-provider')
    expect(providerReadme).toContain('content/')
    expect(providerReadme).toContain('qtcloud-auth')
  })

  it('部署架构里的桶名与镜像来自工作流', () => {
    const deployWorkflow = available ? read('.github/workflows/deploy-provider.yml') : ''
    for (const bucket of ['qtclass-site', 'qtclass-lite', 'qtclass-studio']) {
      expect(workflows, bucket).toContain(bucket)
    }
    expect(deployWorkflow).toContain('qtclass-provider')
    expect(deployWorkflow).toContain('terraform')
  })

  it('构成图里登记了四条产品线', () => {
    const diagram = architecture('provider')!.diagrams[0]
    expect(diagram.groups?.map((group) => group.id)).toEqual([
      'group-qtclass',
      'group-qtdata',
      'group-qtcloud',
      'group-qtconsult',
    ])
  })

  it('qtdata 侧的 provider 与 MCP 事实来自 qtcloud-data 仓', () => {
    const dataRoot = resolve(process.cwd(), '../../../../../../domains/quanttide-data/apps/qtcloud-data')
    if (!existsSync(dataRoot)) return
    const mcpReadme = readFileSync(resolve(dataRoot, 'src/mcp-server/README.md'), 'utf8')
    expect(mcpReadme).toContain('api.quanttide.com/qtcloud-auth')
    const providerReadme = readFileSync(resolve(dataRoot, 'src/provider/README.md'), 'utf8')
    expect(providerReadme).toContain('/blueprints')
  })
})

describe.skipIf(!existsSync(QTCLOUD_ROOT))('量潮云端位与 qtcloud 仓一致', () => {
  const workflows = existsSync(QTCLOUD_ROOT)
    ? ['deploy-lite.yml', 'deploy-site.yml', 'deploy-studio.yml']
        .map((name) => readFrom(QTCLOUD_ROOT, `.github/workflows/${name}`))
        .join('\n')
    : ''

  it('端位域名在工作流里出现', () => {
    for (const domain of [
      'lite.cloud.quanttide.com',
      'cloud.quanttide.com',
      'studio.cloud.quanttide.com',
    ]) {
      expect(workflows, domain).toContain(domain)
    }
  })

  it('服务端接口来自 README', () => {
    const readme = readFrom(QTCLOUD_ROOT, 'src/provider/README.md')
    expect(readme).toContain('/healthz')
  })
})

describe.skipIf(!existsSync(QTCONSULT_ROOT))('量潮咨询端位与 qtconsult 仓一致', () => {
  const workflows = existsSync(QTCONSULT_ROOT)
    ? ['deploy-lite.yml', 'deploy-site.yml']
        .map((name) => readFrom(QTCONSULT_ROOT, `.github/workflows/${name}`))
        .join('\n')
    : ''

  it('端位域名在工作流里出现', () => {
    for (const domain of ['lite.consult.quanttide.com', 'consult.quanttide.com']) {
      expect(workflows, domain).toContain(domain)
    }
  })

  it('服务端接口来自 README', () => {
    const readme = readFrom(QTCONSULT_ROOT, 'src/provider/README.md')
    expect(readme).toContain('/workspaces')
  })
})
