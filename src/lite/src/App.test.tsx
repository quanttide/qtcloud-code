import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { architecture } from './models/architecture'

const target = architecture('qtclass')!

describe('编程云 Lite（只有分层，不画线）', () => {
  it('一张图，节点数与数据一致', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('svg[role="img"]').length).toBe(1)
    expect(container.querySelectorAll('.node').length).toBe(target.diagrams[0].nodes.length)
  })

  it('一条连线也没有', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('.edge').length).toBe(0)
    expect(container.querySelectorAll('.edgeLabel').length).toBe(0)
    expect(container.querySelectorAll('path').length).toBe(0)
  })

  it('层名都在，且层数对得上', () => {
    const { container } = render(<App />)
    const labels = Array.from(container.querySelectorAll('.bandLabel')).map((node) => node.textContent)
    expect(labels).toEqual(target.diagrams[0].columns.map((column) => column.label))
  })

  it('除图之外没有别的文字，零按钮零链接', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('h1, h2, h3, p, ul, ol, footer, header').length).toBe(0)
    expect(container.querySelectorAll('button').length).toBe(0)
    expect(container.querySelectorAll('a').length).toBe(0)
  })
})
