import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { architecture } from './models/architecture'

const target = architecture('provider')!
const diagram = target.diagrams[0]

describe('编程云 Lite（分层 + 客户端分区，不画线）', () => {
  it('一张图，节点数与数据一致，一条线也没有', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('svg[role="img"]').length).toBe(1)
    expect(container.querySelectorAll('.node').length).toBe(diagram.nodes.length)
    expect(container.querySelectorAll('svg path').length).toBe(0)
  })

  it('客户端按产品线分区：四个虚线框，组名都在', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('.groupBox').length).toBe(4)
    const labels = Array.from(container.querySelectorAll('.groupLabel')).map((node) => node.textContent)
    expect(labels).toEqual([
      '量潮课堂（qtclass）',
      '量潮数据（qtdata）',
      '量潮云（qtcloud）',
      '量潮咨询（qtconsult）',
    ])
  })

  it('四个产品线组排成两列网格：每行两组、同排同高，不堆成竖列', () => {
    const { container } = render(<App />)
    const boxes = Array.from(container.querySelectorAll('.groupBox'))
    const place = boxes.map((box) => ({
      x: Number(box.getAttribute('x')),
      y: Number(box.getAttribute('y')),
    }))
    expect(place).toHaveLength(4)
    expect(new Set(place.map((p) => p.x)).size, '两列').toBe(2)
    expect(new Set(place.map((p) => p.y)).size, '两行').toBe(2)
    for (const y of new Set(place.map((p) => p.y))) {
      expect(place.filter((p) => p.y === y), `行 y=${y} 应有两组`).toHaveLength(2)
    }
  })

  it('谁在干活层四个服务端同一行并列，不折成两行', () => {
    const { container } = render(<App />)
    const ids = ['class-provider', 'data-provider', 'cloud-provider', 'consult-provider']
    const ys = ids.map((id) => Number(container.querySelector(`[data-id="${id}"]`)?.getAttribute('y')))
    expect(ys).toHaveLength(4)
    expect(new Set(ys).size, '四个服务端应同 y 并列').toBe(1)
  })

  it('层名都在，顺序与数据一致', () => {
    const { container } = render(<App />)
    const labels = Array.from(container.querySelectorAll('.bandLabel')).map((node) => node.textContent)
    expect(labels).toEqual(diagram.columns.map((column) => column.label))
  })

  it('除图之外没有别的文字，零按钮零链接', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('h1, h2, h3, p, ul, ol, footer, header').length).toBe(0)
    expect(container.querySelectorAll('button').length).toBe(0)
    expect(container.querySelectorAll('a').length).toBe(0)
  })

  it('每个节点都上屏一句通俗解释', () => {
    const { container } = render(<App />)
    const details = Array.from(container.querySelectorAll('.nodeDetail')).map((node) => node.textContent)
    const expected = diagram.nodes.map((node) => node.detail)
    expect(details).toEqual(expected)
    for (const text of details) expect(text?.trim().length).toBeGreaterThan(0)
  })

  it('域名与接口只进悬停，不占正行', () => {
    const { container } = render(<App />)
    const titles = Array.from(container.querySelectorAll('svg title')).map((node) => node.textContent)
    expect(titles).toEqual(diagram.nodes.map((node) => node.meta))
    const onCanvas = Array.from(container.querySelectorAll('.nodeName, .nodeEn, .nodeDetail'))
      .map((node) => node.textContent)
      .join(' ')
    expect(onCanvas).not.toContain('.com')
    expect(onCanvas).not.toContain('/content')
  })
})
