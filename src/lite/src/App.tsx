import { useEffect, useState } from 'react'
import { architecture, nodesIn } from './models/architecture'
import type { Diagram, Node } from './models/architecture'

/**
 * 纵向分层：一层一行，层内节点横排，层与层自上而下。
 * 应用架构回答「跑起来谁调谁」，部署架构回答「改动发到哪」；页面只放这两张图。
 */
const W = 200
const H = 62
const GAP = 26
const ROW_GAP = 18
const BAND_LABEL_H = 22
const BAND_GAP = 40
const TITLE_H = 34
const PAD = 16

type Placed = { node: Node; x: number; y: number }

/** 窄屏每行两个、宽屏每行四个：层是纵向的，层内折行 */
function usePerRow(): number {
  const [perRow, setPerRow] = useState(() => (typeof window === 'undefined' ? 4 : window.innerWidth < 680 ? 2 : 4))
  useEffect(() => {
    const onResize = () => setPerRow(window.innerWidth < 680 ? 2 : 4)
    window.addEventListener('resize', onResize)
    return () => window.removeEventListener('resize', onResize)
  }, [])
  return perRow
}

function DiagramFigure({ diagram }: { diagram: Diagram }) {
  const perRow = usePerRow()
  const bands = diagram.columns.filter((column) => nodesIn(diagram, column.key).length > 0)

  const rowWidth = (count: number) => count * W + (count - 1) * GAP
  const bandRows = (count: number) => Math.ceil(count / perRow)
  const widestRow = Math.max(...bands.map((band) => rowWidth(Math.min(nodesIn(diagram, band.key).length, perRow))))
  const width = widestRow + PAD * 2

  let cursorY = TITLE_H + 8
  const bandTop = new Map<string, number>()
  const bandLabelY = new Map<string, number>()
  for (const band of bands) {
    const rows = bandRows(nodesIn(diagram, band.key).length)
    bandLabelY.set(band.key, cursorY + 12)
    bandTop.set(band.key, cursorY + BAND_LABEL_H + 6)
    cursorY = cursorY + BAND_LABEL_H + 6 + rows * H + (rows - 1) * ROW_GAP + BAND_GAP
  }
  const height = cursorY - BAND_GAP + PAD

  const placed: Placed[] = bands.flatMap((band) => {
    const items = nodesIn(diagram, band.key)
    const top = bandTop.get(band.key)!
    const rows: Node[][] = []
    for (let index = 0; index < items.length; index += perRow) {
      rows.push(items.slice(index, index + perRow))
    }
    return rows.flatMap((row, rowIndex) => {
      const startX = (width - rowWidth(row.length)) / 2
      const y = top + rowIndex * (H + ROW_GAP)
      return row.map((node, index) => ({ node, x: startX + index * (W + GAP), y }))
    })
  })
  const at = new Map(placed.map((item) => [item.node.id, item]))

  // 汇入同一目标的多条边，标签沿曲线错开
  const targetSeen = new Map<string, number>()
  const labelT = (toId: string) => {
    const index = targetSeen.get(toId) ?? 0
    targetSeen.set(toId, index + 1)
    return Math.min(0.5 + index * 0.13, 0.85)
  }

  const labels: { key: string; x: number; y: number; anchor: 'start' | 'middle'; text: string }[] = []
  const markerId = `arrow-${diagram.id}`

  return (
    <figure className="canvas">
      <div className="canvasScroll">
        <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label={`${diagram.title}：${diagram.question}`}>
          <defs>
            <marker
              id={markerId}
              viewBox="0 0 10 10"
              refX="9"
              refY="5"
              markerWidth="7"
              markerHeight="7"
              orient="auto-start-reverse"
            >
              <path className="edgeHead" d="M 0 0 L 10 5 L 0 10 z" />
            </marker>
          </defs>

          <text className="diagramTitle" x={PAD} y={22}>
            {diagram.title}
          </text>

          {bands.map((band) => (
            <text className="bandLabel" key={band.key} x={PAD} y={bandLabelY.get(band.key)!}>
              {band.label}
            </text>
          ))}

          {diagram.edges.map((edge) => {
            const from = at.get(edge.from)
            const to = at.get(edge.to)
            if (!from || !to) return null

            const fromCx = from.x + W / 2
            const fromCy = from.y + H / 2
            const toCx = to.x + W / 2
            const toCy = to.y + H / 2
            const dx = toCx - fromCx
            const dy = toCy - fromCy

            // 跨行的边一律走「下沿→上沿」；同一行内才用左右边中点
            const vertical = Math.abs(dy) > 1
            const startX = vertical ? fromCx : dx > 0 ? from.x + W : from.x
            const startY = vertical ? (dy > 0 ? from.y + H : from.y) : fromCy
            const endX = vertical ? toCx : dx > 0 ? to.x : to.x + W
            const endY = vertical ? (dy > 0 ? to.y : to.y + H) : toCy

            const curve = vertical
              ? `M ${startX} ${startY} C ${startX} ${(startY + endY) / 2}, ${endX} ${(startY + endY) / 2}, ${endX} ${endY}`
              : `M ${startX} ${startY} C ${(startX + endX) / 2} ${startY}, ${(startX + endX) / 2} ${endY}, ${endX} ${endY}`

            // 标签落在箭头附近（曲线 78% 处），避免压到上一行的方框
            const midY = (startY + endY) / 2
            // 最上一层出发的边标签贴近起点（层下方是空的），其余沿曲线错开
            const topRowY = Math.min(...placed.map((item) => item.y))
            const fromTopBand = from.y === topRowY
            const t = vertical ? (fromTopBand ? 0.34 : labelT(edge.to)) : 0.5
            const bezier = (p0: number, p1: number, p2: number, p3: number) => {
              const u = 1 - t
              return u * u * u * p0 + 3 * u * u * t * p1 + 3 * u * t * t * p2 + t * t * t * p3
            }
            const labelX = vertical ? bezier(startX, startX, endX, endX) + 7 : (startX + endX) / 2
            const labelY = vertical ? bezier(startY, midY, midY, endY) + 4 : startY - 8
            const anchor: 'start' | 'middle' = vertical ? 'start' : 'middle'

            if (!fromTopBand) {
              labels.push({ key: `${edge.from}-${edge.to}`, x: labelX, y: labelY, anchor, text: edge.label })
            }
            return <path key={`${edge.from}-${edge.to}`} className="edge" markerEnd={`url(#${markerId})`} d={curve} />
          })}

          {placed.map(({ node, x, y }) => (
            <g key={node.id}>
              <rect className={`node node--${node.style ?? 'solid'}`} x={x} y={y} width={W} height={H} rx={13} />
              <text className="nodeName" x={x + W / 2} y={y + H / 2 - 3} textAnchor="middle">
                {node.name}
              </text>
              {node.meta ? (
                <text className="nodeMeta" x={x + W / 2} y={y + H / 2 + 17} textAnchor="middle">
                  {node.meta}
                </text>
              ) : null}
            </g>
          ))}
          {labels.map((label) => (
            <text className="edgeLabel" key={label.key} x={label.x} y={label.y} textAnchor={label.anchor}>
              {label.text}
            </text>
          ))}
        </svg>
      </div>
    </figure>
  )
}

export default function App() {
  const target = architecture('qtclass')
  if (!target) return null
  return (
    <main className="page">
      {target.diagrams.map((diagram) => (
        <DiagramFigure key={diagram.id} diagram={diagram} />
      ))}
    </main>
  )
}
