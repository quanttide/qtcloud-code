import type { Language } from '../../src/models/product'

// 正本：.quanttide/product/product-features.yaml（features.languages）
const languages: Language[] = [
  { name: 'Rust', parser: 'tree-sitter-rust', ext: '.rs' },
  { name: 'Python', parser: 'tree-sitter-python', ext: '.py' },
  { name: 'Go', parser: 'tree-sitter-go', ext: '.go' },
  { name: 'Dart', parser: 'tree-sitter-dart', ext: '.dart' },
  { name: 'TypeScript', parser: 'tree-sitter-typescript', ext: '.ts / .tsx' },
]

export default languages
