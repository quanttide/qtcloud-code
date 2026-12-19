/// 系统架构图的契约与数据。
///
/// 只靠分层表达：一层一段，段序即依赖方向，层内不画连线。
/// 同一层里属于不同产品线的客户端，用虚线框分区。
/// 每个节点三行：中文名 / 括号真名 / 一句通俗解释；域名与接口只进悬停。
library;

enum NodeStyle { solid, accent, dashed }

class ArchitectureNode {
  const ArchitectureNode({
    required this.id,
    required this.column,
    required this.name,
    required this.detail,
    this.meta,
    this.style = NodeStyle.solid,
  });

  final String id;
  final String column;
  final String name;
  final String detail;
  final String? meta;
  final NodeStyle style;
}

class ArchitectureColumn {
  const ArchitectureColumn({required this.key, required this.label});

  final String key;
  final String label;
}

class ArchitectureGroup {
  const ArchitectureGroup({
    required this.id,
    required this.label,
    required this.members,
  });

  final String id;
  final String label;
  final List<String> members;
}

class ArchitectureDiagram {
  const ArchitectureDiagram({
    required this.id,
    required this.title,
    required this.question,
    required this.columns,
    required this.nodes,
    this.groups = const [],
  });

  final String id;
  final String title;
  final String question;
  final List<ArchitectureColumn> columns;
  final List<ArchitectureNode> nodes;
  final List<ArchitectureGroup> groups;

  List<ArchitectureNode> nodesIn(String columnKey) =>
      nodes.where((node) => node.column == columnKey).toList(growable: false);
}

class Architecture {
  const Architecture({
    required this.system,
    required this.title,
    required this.asOf,
    required this.diagrams,
  });

  final String system;
  final String title;
  final String asOf;
  final List<ArchitectureDiagram> diagrams;
}

// 事实来源：qtclass 仓 src/provider 的 config / handler 源码与各端 README；
// qtcloud-data 仓 src/provider/README 与 .github/workflows/*.yml。
// 文案口径以用户定义为准：服务端 / 小程序 / 工作台 / 命令行工具 / 账号系统，
// 每个节点一句通俗解释；域名与接口路径等技术标识只进悬停（meta）。
const Architecture providerArchitecture = Architecture(
  system: 'provider',
  title: '量潮四条业务线',
  asOf: '2026-12-09',
  diagrams: [
    ArchitectureDiagram(
      id: 'provider',
      title: '量潮四条业务线：四层依赖',
      question: '只靠分层：产品线同层、上面调下面，虚线是客户端分区',
      columns: [
        ArchitectureColumn(key: 'clients', label: '谁在用'),
        ArchitectureColumn(key: 'entry', label: '从哪进'),
        ArchitectureColumn(key: 'core', label: '谁在干活'),
        ArchitectureColumn(key: 'platform', label: '背后靠谁'),
      ],
      groups: [
        ArchitectureGroup(
          id: 'group-qtclass',
          label: '量潮课堂（qtclass）',
          members: ['class-lite', 'class-studio', 'class-cli'],
        ),
        ArchitectureGroup(
          id: 'group-qtdata',
          label: '量潮数据（qtdata）',
          members: ['data-lite', 'data-studio', 'data-cli', 'data-mcp'],
        ),
        ArchitectureGroup(
          id: 'group-qtcloud',
          label: '量潮云（qtcloud）',
          members: ['cloud-lite', 'cloud-studio', 'cloud-site'],
        ),
        ArchitectureGroup(
          id: 'group-qtconsult',
          label: '量潮咨询（qtconsult）',
          members: ['consult-lite', 'consult-site'],
        ),
      ],
      nodes: [
        ArchitectureNode(
          id: 'class-lite',
          column: 'clients',
          name: '量潮课堂小程序（qtclass-lite）',
          detail: '学员访问课堂的入口',
          meta: 'lite.class.quanttide.com',
        ),
        ArchitectureNode(
          id: 'class-studio',
          column: 'clients',
          name: '量潮课堂工作台（Studio）',
          detail: '工作人员管理课程与报名的入口',
          meta: 'studio.class.quanttide.com',
        ),
        ArchitectureNode(
          id: 'class-cli',
          column: 'clients',
          name: '量潮课堂命令行工具（CLI）',
          detail: '在终端里运行，目前不联网',
          meta: 'Rust 二进制',
        ),
        ArchitectureNode(
          id: 'data-lite',
          column: 'clients',
          name: '解决方案清单（Lite）',
          detail: '查看在研解决方案清单的网页',
          meta: 'lite.data.cloud.quanttide.com',
        ),
        ArchitectureNode(
          id: 'data-studio',
          column: 'clients',
          name: '量潮数据工作台（Studio）',
          detail: '浏览方案蓝图与运行记录',
          meta: 'data.cloud.quanttide.com',
        ),
        ArchitectureNode(
          id: 'data-cli',
          column: 'clients',
          name: '量潮数据命令行工具（CLI）',
          detail: '生成方案蓝图的工具',
          meta: '生成 Specification / Blueprint',
        ),
        ArchitectureNode(
          id: 'data-mcp',
          column: 'clients',
          name: 'MCP 连接器',
          detail: '让 AI 助手直接调用数据服务',
          meta: '令牌校验与客户代表权',
        ),
        ArchitectureNode(
          id: 'cloud-lite',
          column: 'clients',
          name: '量潮云 Lite（qtcloud-lite）',
          detail: '各云 Lite 的入口目录',
          meta: 'lite.cloud.quanttide.com',
        ),
        ArchitectureNode(
          id: 'cloud-studio',
          column: 'clients',
          name: '量潮云工作台（Studio）',
          detail: '点开各云后台的入口列表',
          meta: 'studio.cloud.quanttide.com',
        ),
        ArchitectureNode(
          id: 'cloud-site',
          column: 'clients',
          name: '量潮云门户（Site）',
          detail: '量潮云的门户站',
          meta: 'cloud.quanttide.com',
        ),
        ArchitectureNode(
          id: 'consult-lite',
          column: 'clients',
          name: '量潮咨询 Lite（qtconsult-lite）',
          detail: '解决方案清单与详情',
          meta: 'lite.consult.quanttide.com',
        ),
        ArchitectureNode(
          id: 'consult-site',
          column: 'clients',
          name: '量潮咨询门户（Site）',
          detail: '量潮咨询的门面站',
          meta: 'consult.quanttide.com',
        ),
        ArchitectureNode(
          id: 'gateway',
          column: 'entry',
          name: '公共 API 网关',
          detail: '所有请求的统一入口，转给对应服务',
          meta: '/qtclass · /qtcloud-auth',
          style: NodeStyle.accent,
        ),
        ArchitectureNode(
          id: 'class-provider',
          column: 'core',
          name: '量潮课堂服务端（qtclass-provider）',
          detail: '管理量潮课堂的原始业务数据',
          meta: '/courses · /cohorts · /content · /me · /healthz',
          style: NodeStyle.accent,
        ),
        ArchitectureNode(
          id: 'data-provider',
          column: 'core',
          name: '量潮数据服务端（qtdata-provider）',
          detail: '接收方案蓝图并执行数据流水线',
          meta: '/blueprints · /process/jobs',
          style: NodeStyle.accent,
        ),
        ArchitectureNode(
          id: 'cloud-provider',
          column: 'core',
          name: '量潮云服务端（qtcloud-provider）',
          detail: '门户的数据通道，目前只有健康检查',
          meta: '/healthz',
          style: NodeStyle.accent,
        ),
        ArchitectureNode(
          id: 'consult-provider',
          column: 'core',
          name: '量潮咨询服务端（qtconsult-provider）',
          detail: '咨询看板的工作区、项目与任务卡',
          meta: '/workspaces · /projects · /cards',
          style: NodeStyle.accent,
        ),
        ArchitectureNode(
          id: 'platform-auth',
          column: 'platform',
          name: '量潮身份云服务端（qtcloud-auth-provider）',
          detail: '提供用户认证等功能的账号系统',
          meta: '/qtcloud-auth（各端登录与回查都走它）',
          style: NodeStyle.dashed,
        ),
      ],
    ),
  ],
);
