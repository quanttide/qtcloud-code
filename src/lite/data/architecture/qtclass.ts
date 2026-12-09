import type { Architecture } from '../../src/models/architecture'

// 事实来源：qtclass 仓 src/provider 的 config / handler 源码与各端 README；
// qtcloud-data 仓 src/{provider,mcp-server}/README 与 .github/workflows/*.yml
// （守卫见 tests/architecture-source.test.ts）
const provider: Architecture = {
  system: 'provider',
  title: '量潮课堂与量潮数据',
  asOf: '2026-12-09',
  diagrams: [
    {
      id: 'provider',
      title: '量潮课堂与量潮数据：谁调它、它调谁',
      question: '只靠分层：上面调下面，同层并列，虚线是客户端分区',
      columns: [
        { key: 'clients', label: '调用方' },
        { key: 'entry', label: '接入' },
        { key: 'core', label: '核心服务' },
        { key: 'deps', label: '它依赖的' },
      ],
      groups: [
        {
          id: 'group-qtclass',
          label: '量潮课堂（qtclass）',
          members: ['class-lite', 'class-studio', 'class-cli'],
        },
        {
          id: 'group-qtdata',
          label: '量潮数据（qtdata）',
          members: ['data-lite', 'data-studio', 'data-cli', 'data-mcp'],
        },
      ],
      nodes: [
        {
          id: 'class-lite',
          column: 'clients',
          name: '学员任务端（Lite）',
          meta: 'lite.class.quanttide.com',
          style: 'solid',
          detail: '拉 GET /content；登录走 /qtcloud-auth',
        },
        {
          id: 'class-studio',
          column: 'clients',
          name: '运营看板（Studio）',
          meta: 'studio.class.quanttide.com',
          style: 'solid',
          detail: '拉 /courses 等；报名走 /qtclass，登录走 /qtcloud-auth',
        },
        {
          id: 'class-cli',
          column: 'clients',
          name: '命令行（CLI）',
          meta: 'Rust 二进制',
          style: 'solid',
          detail: '目前无网络调用，按目标形态接入同一网关',
        },
        {
          id: 'data-lite',
          column: 'clients',
          name: '解决方案清单（Lite）',
          meta: 'lite.data.cloud.quanttide.com',
          style: 'solid',
          detail: '在研方案清单，带状态与事实源入口',
        },
        {
          id: 'data-studio',
          column: 'clients',
          name: '数据看板（Studio）',
          meta: 'data.cloud.quanttide.com',
          style: 'solid',
          detail: 'Flutter Web，浏览 Blueprint 与运行记录',
        },
        {
          id: 'data-cli',
          column: 'clients',
          name: '命令行（CLI）',
          meta: '生成 Specification / Blueprint',
          style: 'solid',
        },
        {
          id: 'data-mcp',
          column: 'clients',
          name: 'MCP 连接器',
          meta: '令牌校验与客户代表权',
          style: 'solid',
          detail: '把 provider 的九条路由暴露成 MCP 工具，补 provider 自己没有的两件事',
        },
        {
          id: 'gateway',
          column: 'entry',
          name: '公共 API 网关',
          meta: '/qtclass · /qtcloud-auth',
          style: 'accent',
          detail:
            '按前缀分流：/qtclass 进课堂 provider，/qtcloud-auth 进身份云；provider 回查身份也走它',
        },
        {
          id: 'class-provider',
          column: 'core',
          name: 'qtclass-provider',
          meta: '/content 等 5 个接口',
          style: 'accent',
          detail: 'Go，FC 3.0 容器 :8080；/courses、/cohorts、/content、/me、/healthz',
        },
        {
          id: 'data-provider',
          column: 'core',
          name: 'qtcloud-provider',
          meta: '/blueprints · /process/jobs',
          style: 'accent',
          detail: '承接 CLI 生成的 Specification / Blueprint，执行 pipeline run',
        },
        {
          id: 'content',
          column: 'deps',
          name: 'OSS 内容与报名',
          meta: '桶 qtclass-provider',
          style: 'solid',
          detail:
            'content/ 六份 JSON；enrollments/{班}/{sub} 一条报名一个对象。数据侧的蓝图文件不在这个桶里',
        },
        {
          id: 'auth',
          column: 'deps',
          name: '身份云（qtcloud-auth）',
          meta: '经网关 /qtcloud-auth',
          style: 'dashed',
          detail: '课堂 provider 与数据 MCP 都回查 /qtcloud-auth/userinfo',
        },
      ],
    },
  ],
}

export default provider
