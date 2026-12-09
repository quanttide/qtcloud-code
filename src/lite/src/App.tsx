import { architecture, nodesIn } from './models/architecture'
import type { Diagram, Node } from './models/architecture'

/**
 * 两张图各画一张 SVG：应用架构回答「跑起来谁调谁」，部署架构回答「改动发到哪」。
 * 页面只放这两张图，图里的文字属于图本身。
 */
const BOX = { w: 236, h: 66 }
const COL_GAP = 176
const ROW_GAP = 52
const TITLE_H = 34
const HEAD_H = 34
const PAD = 16

function DiagramFigure({ diagram }: { diagram: Diagram }) {
  const columns = diagram.columns.filter((column) => nodesIn(diagram, column.key).length > 0)

  const columnX = columns.map((_, index) => PAD + index * (BOX.w + COL_GAP))
  const columnHeight = columns.map((column) => {
    const count = nodesIn(diagram, column.key).length
    return count * BOX.h + (count - 1) * ROW_GAP
  })
  const tallest = Math.max(...columnHeight)

  const placed = columns.flatMap((column, index) => {
    const offsetY = TITLE_H + HEAD_H + (tallest - columnHeight[index]) / 2
    return nodesIn(diagram, column.key).map((node, row) => ({
      node,
      x: columnX[index],
      y: offsetY + row * (BOX.h + ROW_GAP),
    }))
  })
  const at = new Map(placed.map((item) => [item.node.id, item]))

  const width = columnX[columnX.length - 1] + BOX.w + PAD + 64
  const height = TITLE_H + HEAD_H + tallest + PAD
  const markerId = `arrow-${diagram.id}`

  return (
    <figure className="canvas">
      <div className="canvasScroll">
        <svg
          viewBox={`0 0 ${width} ${height}`}
          role="img"
          aria-label={`${diagram.title}：${diagram.question}`}
        >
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

          {columns.map((column, index) => (
            <text className="colHead" key={column.key} x={columnX[index]} y={TITLE_H + 22}>
              {column.label}
            </text>
          ))}

          {diagram.edges.map((edge) => {
            const from = at.get(edge.from)
            const to = at.get(edge.to)
            if (!from || !to) return null

            const sameColumn = from.x === to.x
            const rowDelta = sameColumn ? Math.round((to.y - from.y) / (BOX.h + ROW_GAP)) : 0

            if (sameColumn && rowDelta === 1) {
              const x = from.x + BOX.w / 2
              return (
                <path
                  key={`${edge.from}-${edge.to}`}
                  className="edge"
                  markerEnd={`url(#${markerId})`}
                  d={`M ${x} ${from.y + BOX.h} L ${x} ${to.y - 4}`}
                />
              )
            }

            const forward = to.x > from.x
            const startX = sameColumn ? from.x + BOX.w : forward ? from.x + BOX.w : from.x
            const startY = from.y + BOX.h / 2
            const endX = sameColumn ? to.x + BOX.w : forward ? to.x : to.x + BOX.w
            const endY = to.y + BOX.h / 2
            const bulge = sameColumn ? 56 : 0
            const curve = sameColumn
              ? `M ${startX} ${startY} C ${startX + bulge} ${startY}, ${endX + bulge} ${endY}, ${endX + 4} ${endY}`
              : `M ${startX} ${startY} C ${(startX + endX) / 2} ${startY}, ${(startX + endX) / 2} ${endY}, ${endX + (forward ? -4 : 4)} ${endY}`

            return <path key={`${edge.from}-${edge.to}`} className="edge" markerEnd={`url(#${markerId})`} d={curve} />
          })}

          {placed.map(({ node, x, y }: { node: Node; x: number; y: number }) => (
            <g key={node.id}>
              <rect
                className={`node node--${node.style ?? 'solid'}`}
                x={x}
                y={y}
                width={BOX.w}
                height={BOX.h}
                rx={14}
              />
              <text className="nodeName" x={x + BOX.w / 2} y={y + BOX.h / 2 - 4} textAnchor="middle">
                {node.name}
              </text>
              {node.meta ? (
                <text className="nodeMeta" x={x + BOX.w / 2} y={y + BOX.h / 2 + 18} textAnchor="middle">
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
