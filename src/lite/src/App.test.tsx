import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'

describe('编程云展示页', () => {
  it('四节都在', () => {
    render(<App />)
    for (const heading of ['能力', '检测规则', '支持语言', '它替谁解决什么']) {
      expect(screen.getByRole('heading', { name: heading })).toBeTruthy()
    }
  })

  it('打开即见内容：定位、规则与语言', () => {
    const { container } = render(<App />)
    const text = container.textContent ?? ''
    expect(text).toContain('多语言代码静态分析与质量检测 CLI')
    expect(text).toContain('long-function')
    expect(text).toContain('tree-sitter-rust')
    expect(text).toContain('三级阈值 MUST/SHOULD/MAY，不依赖主观判断')
  })

  it('只读镜像：零按钮、零链接', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('button').length).toBe(0)
    expect(container.querySelectorAll('a').length).toBe(0)
  })

  it('系统构成节在页面上，含分层与调用关系', () => {
    const { container } = render(<App />)
    expect(screen.getByRole('heading', { name: /系统构成/ })).toBeTruthy()
    const text = container.textContent ?? ''
    expect(text).toContain('访问面')
    expect(text).toContain('数据面')
    expect(text).toContain('lite.class.quanttide.com')
    expect(text).toContain('谁调谁')
    expect(text).toContain('明确不在依赖范围')
  })
})
