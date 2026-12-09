import { useEffect, useState } from 'react'
import { architecture, nodesIn } from './models/architecture'
import type { Diagram, Node } from './models/architecture'

/**
 * 只靠分层表达：一层一行，层序即依赖方向，层内不画任何连线。
 * 页面只放这一张图，图里的文字属于图本身。
 */
const W = 210
const H = 64
const GAP = 26
const ROW_GAP = 20
const BAND_LABEL_H = 22
const BAND_GAP = 46
const TITLE_H = 34
const PAD = 16

/** 窄屏每行两个、宽屏每行三个 */
function usePerRow(): number {
  const [perRow, setPerRow] = useState(() =>
    typeof window === 'undefined' ? 3 : window.innerWidth < 680 ? 2 : 3,
  )
  useEffect(() => {
    const onResize = () => setPerRow(window.innerWidth < 680 ? 2 : 3)
    window.addEventListener('resize', onResize)
    return () => window.removeEventListener('resize', onResize)
  }, [])
  return perRow
}

function DiagramFigure({ diagram, perRow }: { diagram: Diagram; perRow: number }) {
  const bands = diagram.columns.filter((column) => nodesIn(diagram, column.key).length > 0)

  const rowWidth = (count: number) => count * W + (count - 1) * GAP
  const widestRow = Math.max(
    ...bands.map((band) => rowWidth(Math.min(nodesIn(diagram, band.key).length, perRow))),
  )
  const width = widestRow + PAD * 2

  let cursorY = TITLE_H + 8
  const bandLabelY = new Map<string, number>()
  const bandTop = new Map<string, number>()
  for (const band of bands) {
    const rows = Math.ceil(nodesIn(diagram, band.key).length / perRow)
    bandLabelY.set(band.key, cursorY + 12)
    bandTop.set(band.key, cursorY + BAND_LABEL_H + 6)
    cursorY = cursorY + BAND_LABEL_H + 6 + rows * H + (rows - 1) * ROW_GAP + BAND_GAP
  }
  const height = cursorY - BAND_GAP + PAD

  const placed = bands.flatMap((band) => {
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

  return (
    <figure className="canvas">
      <div className="canvasScroll">
        <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label={`${diagram.title}：${diagram.question}`}>
          <text className="diagramTitle" x={PAD} y={22}>
            {diagram.title}
          </text>

          {bands.map((band) => (
            <text className="bandLabel" key={band.key} x={PAD} y={bandLabelY.get(band.key)!}>
              {band.label}
            </text>
          ))}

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
  const perRow = usePerRow()
  if (!target) return null
  return (
    <main className="page">
      {target.diagrams.map((diagram) => (
        <DiagramFigure key={diagram.id} diagram={diagram} perRow={perRow} />
      ))}
    </main>
  )
}
