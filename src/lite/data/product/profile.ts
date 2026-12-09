import type { ProductProfile } from '../../src/models/product'

// 正本：.quanttide/product/product-profile.yaml
const profile: ProductProfile = {
  name: 'qtcloud-code-cli',
  description: '多语言代码静态分析与质量检测 CLI',
  version: '0.1.0',
  capabilities: [
    { name: '多语言静态分析', description: 'tree-sitter 解析 + 规则引擎，支持 5 种语言' },
    { name: '增量质量检测', description: '三级阈值 MUST/SHOULD/MAY，区分阻塞、建议、可选' },
    { name: '可配置规则系统', description: 'contract.yaml 按项目配置阈值和启用规则' },
    { name: '编译器级检测', description: '集成 cargo check，检测未使用变量等编译警告' },
    { name: '项目结构检测', description: '文件映射分析，检测缺少测试等项目级问题' },
    { name: '符号级代码变换', description: 'tree-sitter 符号表分析 + 安全重命名（dry-run 预览）' },
  ],
  needs: [
    {
      need: '客观标准',
      problem: 'Code Review 靠 reviewer 经验判断太长',
      solution: '三级阈值 MUST/SHOULD/MAY，不依赖主观判断',
    },
    {
      need: '可复现',
      problem: '同一个项目两次 review 结果不同',
      solution: '纯规则引擎 + tree-sitter AST，相同代码相同结果',
    },
    {
      need: '无侵入',
      problem: '不想改项目现有工具链',
      solution: 'review 只读不写，--status 输出到单独文件',
    },
    {
      need: '可配置',
      problem: '不同团队对长函数标准不同',
      solution: 'contract.yaml 按项目配置阈值和启用规则',
    },
    {
      need: '增量适用',
      problem: '旧项目到处都是问题，无法一次性修完',
      solution: '三级阈值 —— MAY 可忽略，SHOULD 建议，MUST 阻塞',
    },
    {
      need: '便宜',
      problem: '不想为代码质量工具付费或架设 LLM',
      solution: '纯规则引擎，零外部依赖，cargo install 即用',
    },
  ],
}

export default profile
