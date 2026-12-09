import type { Architecture } from '../../src/models/architecture'

// 事实来源：qtclass 仓 src/provider 的 config / handler 源码、src/{lite,studio,cli}/README.md、
// .github/workflows/*.yml、manifests/terraform/{fc,oss}.tf
// （守卫见 tests/architecture-source.test.ts）
const qtclass: Architecture = {
  system: 'qtclass',
  title: 'qtclass-provider',
  asOf: '2026-12-09',
  diagrams: [
    {
      id: 'provider',
      title: 'qtclass-provider 的应用架构',
      question: '谁调它、它调谁——只画 provider 这条链',
      columns: [
        { key: 'clients', label: '调用方' },
        { key: 'entry', label: '接入' },
        { key: 'core', label: '核心' },
        { key: 'deps', label: '它依赖的' },
      ],
      nodes: [
        {
          id: 'lite',
          column: 'clients',
          name: '学员任务端（Lite）',
          meta: 'lite.class.quanttide.com',
          style: 'solid',
          detail: '拉 GET /content；登录另走 /qtcloud-auth',
        },
        {
          id: 'studio',
          column: 'clients',
          name: '运营看板（Studio）',
          meta: 'studio.class.quanttide.com',
          style: 'solid',
          detail: '拉 /courses 等；报名走 /qtclass，登录走 /qtcloud-auth',
        },
        {
          id: 'cli',
          column: 'clients',
          name: '命令行（CLI）',
          meta: 'Rust 二进制',
          style: 'solid',
          detail: '目前无网络调用，按目标形态接入同一网关',
        },
        {
          id: 'gateway',
          column: 'entry',
          name: '公共 API 网关',
          meta: 'api.quanttide.com/qtclass',
          style: 'accent',
          detail: '按前缀分流：/qtclass 进 provider，/qtcloud-auth 进身份云',
        },
        {
          id: 'provider',
          column: 'core',
          name: 'qtclass-provider',
          meta: '/courses /cohorts /content /me /healthz',
          style: 'accent',
          detail: 'Go，FC 3.0 容器 :8080；内容读自 OSS，报名写回 OSS，身份以身份云为准',
        },
        {
          id: 'content',
          column: 'deps',
          name: 'OSS 内容与报名',
          meta: '桶 qtclass-provider',
          style: 'solid',
          detail:
            'content/ 六份 JSON（courses / cohorts / examples / lessons / tasks / lite-courses）；enrollments/{班}/{sub} 一条报名一个对象',
        },
        {
          id: 'auth',
          column: 'deps',
          name: '身份云（qtcloud-auth）',
          meta: '经网关 /qtcloud-auth',
          style: 'dashed',
          detail: 'provider 回查 /qtcloud-auth/userinfo，出站仍走 api.quanttide.com 网关',
        },
      ],
      edges: [
        { from: 'lite', to: 'gateway', label: 'GET /content' },
        { from: 'studio', to: 'gateway', label: '/courses' },
        { from: 'cli', to: 'gateway', label: '调用服务端' },
        { from: 'gateway', to: 'provider', label: '/qtclass' },
        { from: 'provider', to: 'content', label: '读写' },
        { from: 'provider', to: 'auth', label: '经网关回查' },
      ],
    },
  ],
}

export default qtclass
