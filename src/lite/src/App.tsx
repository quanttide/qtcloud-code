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

  // 同一对行之间的多条边横向错开，上下两条才不会叠成一条
  const pairCount = new Map<string, number>()
  const offsetOf = (fromY: number, toY: number) => {
    const key = `${Math.min(fromY, toY)}-${Math.max(fromY, toY)}`
    const index = pairCount.get(key) ?? 0
    pairCount.set(key, index + 1)
    return index === 0 ? 0 : (index % 2 === 1 ? 1 : -1) * 26 * Math.ceil(index / 2)
  }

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

            // 上下为主就用上下锚点，左右为主就用左右锚点
            const vertical = Math.abs(dy) >= Math.abs(dx) && dy > 0
            const upward = dy < 0
            const shift = vertical ? offsetOf(from.y, to.y) : 0
            const startX = upward
              ? from.x + W
              : (vertical ? fromCx : dx > 0 ? from.x + W : from.x) + shift
            const startY = upward ? fromCy : vertical ? from.y + H : fromCy
            const endX = upward
              ? to.x + W
              : (vertical ? toCx : dx > 0 ? to.x : to.x + W) + shift
            const endY = upward ? toCy : vertical ? to.y : toCy

            const bulge = 52
            const curve = upward
              ? `M ${startX} ${startY} C ${startX + bulge} ${startY}, ${endX + bulge} ${endY}, ${endX} ${endY}`
              : vertical
                ? `M ${startX} ${startY} C ${startX} ${(startY + endY) / 2}, ${endX} ${(startY + endY) / 2}, ${endX} ${endY}`
                : `M ${startX} ${startY} C ${(startX + endX) / 2} ${startY}, ${(startX + endX) / 2} ${endY}, ${endX} ${endY}`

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
