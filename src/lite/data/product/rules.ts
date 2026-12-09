import type { Rule } from '../../src/models/product'

// 正本：.quanttide/product/product-features.yaml（features.rules）
const rules: Rule[] = [
  {
    id: 'long-function',
    detection: 'tree-sitter 函数体 AST 节点行数',
    thresholds: [30, 50, 80],
  },
  {
    id: 'long-parameter-list',
    detection: 'tree-sitter 参数节点计数',
    thresholds: [4, 6, 9],
  },
  {
    id: 'rust-wide-unsafe',
    detection: 'tree-sitter 语句计数',
    thresholds: [3, 5, 8],
  },
  {
    id: 'unused-variable',
    detection: 'cargo check 编译输出',
    threshold: 'SHOULD',
  },
  {
    id: 'missing-tests',
    detection: '源文件到测试文件映射',
    threshold: 'MUST',
  },
]

export default rules
