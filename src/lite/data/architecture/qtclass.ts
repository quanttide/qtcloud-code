import type { Architecture } from '../../src/models/architecture'

// 事实来源：qtclass 仓 src/provider 的 config / handler 源码与各端 README；
// qtcloud-data 仓 src/{provider,mcp-server}/README 与 .github/workflows/*.yml
// （守卫见 tests/architecture-source.test.ts）
// 文案口径以用户定义为准：服务端 / 小程序 / 工作台 / 命令行工具 / 账号系统，
// 每个节点一句通俗解释；域名与接口路径等技术标识只进悬停（meta）。
const provider: Architecture = {
  system: 'provider',
  title: '量潮课堂与量潮数据',
  asOf: '2026-12-09',
  diagrams: [
    {
      id: 'provider',
      title: '量潮课堂与量潮数据：四层依赖',
      question: '只靠分层：产品线同层、上面调下面，虚线是客户端分区',
      columns: [
        { key: 'clients', label: '谁在用' },
        { key: 'entry', label: '从哪进' },
        { key: 'core', label: '谁在干活' },
        { key: 'platform', label: '背后靠谁' },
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
          name: '量潮课堂小程序（qtclass-lite）',
          detail: '学员访问课堂的入口',
          meta: 'lite.class.quanttide.com',
          style: 'solid',
        },
        {
          id: 'class-studio',
          column: 'clients',
          name: '量潮课堂工作台（Studio）',
          detail: '工作人员管理课程与报名的入口',
          meta: 'studio.class.quanttide.com',
          style: 'solid',
        },
        {
          id: 'class-cli',
          column: 'clients',
          name: '量潮课堂命令行工具（CLI）',
          detail: '在终端里运行，目前不联网',
          meta: 'Rust 二进制',
          style: 'solid',
        },
        {
          id: 'data-lite',
          column: 'clients',
          name: '解决方案清单（Lite）',
          detail: '查看在研解决方案清单的网页',
          meta: 'lite.data.cloud.quanttide.com',
          style: 'solid',
        },
        {
          id: 'data-studio',
          column: 'clients',
          name: '量潮数据工作台（Studio）',
          detail: '浏览方案蓝图与运行记录',
          meta: 'data.cloud.quanttide.com',
          style: 'solid',
        },
        {
          id: 'data-cli',
          column: 'clients',
          name: '量潮数据命令行工具（CLI）',
          detail: '生成方案蓝图的工具',
          meta: '生成 Specification / Blueprint',
          style: 'solid',
        },
        {
          id: 'data-mcp',
          column: 'clients',
          name: 'MCP 连接器',
          detail: '让 AI 助手直接调用数据服务',
          meta: '令牌校验与客户代表权',
          style: 'solid',
        },
        {
          id: 'gateway',
          column: 'entry',
          name: '公共 API 网关',
          detail: '所有请求的统一入口，转给对应服务',
          meta: '/qtclass · /qtcloud-auth',
          style: 'accent',
        },
        {
          id: 'class-provider',
          column: 'core',
          name: '量潮课堂服务端（qtclass-provider）',
          detail: '管理量潮课堂的原始业务数据',
          meta: '/courses · /cohorts · /content · /me · /healthz',
          style: 'accent',
        },
        {
          id: 'data-provider',
          column: 'core',
          name: '量潮数据服务端（qtdata-provider）',
          detail: '接收方案蓝图并执行数据流水线',
          meta: '/blueprints · /process/jobs',
          style: 'accent',
        },
        {
          id: 'platform-auth',
          column: 'platform',
          name: '量潮身份云服务端（qtcloud-auth-provider）',
          detail: '提供用户认证等功能的账号系统',
          meta: '/qtcloud-auth（各端登录与回查都走它）',
          style: 'dashed',
        },
      ],
    },
  ],
}

export default provider
