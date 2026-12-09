import { architecture, nodesOf } from './models/architecture'
import type { Architecture, Layer } from './models/architecture'

/** 三列分层，实线是调用关系；这一页只有图，没有别的文字 */
const SYSTEM_COLUMNS: { layer: Layer; label: string }[] = [
  { layer: 'access', label: '访问面' },
  { layer: 'data', label: '数据面' },
  { layer: 'support', label: '支撑' },
]

const BOX = { w: 236, h: 66 }
const COL_GAP = 176
const ROW_GAP = 52
const HEAD = 44
const PAD = 16

function SystemGraph({ target }: { target: Architecture }) {
  const columns = SYSTEM_COLUMNS.map(({ layer, label }) => ({
    layer,
    label,
    nodes: nodesOf(target, layer),
  })).filter((column) => column.nodes.length > 0)

  const columnX = columns.map((_, index) => PAD + index * (BOX.w + COL_GAP))
  const columnHeight = columns.map(
    (column) => column.nodes.length * BOX.h + (column.nodes.length - 1) * ROW_GAP,
  )
  const tallest = Math.max(...columnHeight)

  const placed = columns.flatMap((column, index) => {
    const offsetY = HEAD + (tallest - columnHeight[index]) / 2
    return column.nodes.map((node, row) => ({
      node,
      x: columnX[index],
      y: offsetY + row * (BOX.h + ROW_GAP),
    }))
  })
  const at = new Map(placed.map((item) => [item.node.id, item]))

  const width = columnX[columnX.length - 1] + BOX.w + PAD + 64
  const height = HEAD + tallest + PAD
  const markerId = `arrow-${target.system}`

  return (
    <figure className="canvas">
      <div className="canvasScroll">
        <svg
          viewBox={`0 0 ${width} ${height}`}
          role="img"
          aria-label={`${target.title}的系统构成：${columns.map((column) => column.label).join('、')}三列，实线由调用方指向被调用方`}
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

          {columns.map((column, index) => (
            <text className="colHead" key={column.layer} x={columnX[index]} y={24}>
              {column.label}
            </text>
          ))}

          {target.edges.map((edge) => {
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

          {placed.map(({ node, x, y }) => (
            <g key={node.id}>
              <rect className={`node node--${node.layer}`} x={x} y={y} width={BOX.w} height={BOX.h} rx={14} />
              <text className="nodeName" x={x + BOX.w / 2} y={y + BOX.h / 2 - 4} textAnchor="middle">
                {node.name}
              </text>
              <text className="nodeMeta" x={x + BOX.w / 2} y={y + BOX.h / 2 + 18} textAnchor="middle">
                {node.endpoint ?? node.tech}
              </text>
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
      <SystemGraph target={target} />
    </main>
  )
}
