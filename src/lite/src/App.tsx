import { useEffect, useState } from 'react'
import { architecture, nodesIn } from './models/architecture'
import type { Diagram, Node } from './models/architecture'

/**
 * 只靠分层表达：一层一段，段序即依赖方向，层内不画连线。
 * 同一层里属于不同产品线的客户端，用虚线框分区。
 */
const W = 210
const H = 64
const GAP = 26
const ROW_GAP = 20
const GROUP_PAD = 14
const GROUP_LABEL_H = 24
const BAND_LABEL_H = 24
const BAND_GAP = 42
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

type Block = { label?: string; grouped: boolean; rows: Node[][] }

function rowsOf(nodes: Node[], perRow: number): Node[][] {
  const rows: Node[][] = []
  for (let index = 0; index < nodes.length; index += perRow) {
    rows.push(nodes.slice(index, index + perRow))
  }
  return rows
}

function blocksOf(diagram: Diagram, columnKey: string, perRow: number): Block[] {
  const bandNodes = nodesIn(diagram, columnKey)
  const groups = (diagram.groups ?? []).filter((group) =>
    group.members.some((id) => bandNodes.some((node) => node.id === id)),
  )
  const byId = new Map(bandNodes.map((node) => [node.id, node]))

  const blocks: Block[] = groups.map((group) => ({
    label: group.label,
    grouped: true,
    rows: rowsOf(
      group.members.map((id) => byId.get(id)).filter((node): node is Node => Boolean(node)),
      perRow,
    ),
  }))

  const groupedIds = new Set(groups.flatMap((group) => group.members))
  const rest = bandNodes.filter((node) => !groupedIds.has(node.id))
  if (rest.length > 0) blocks.push({ grouped: false, rows: rowsOf(rest, perRow) })

  return blocks
}

function blockWidth(block: Block): number {
  const widest = Math.max(...block.rows.map((row) => row.length * W + (row.length - 1) * GAP))
  return block.grouped ? widest + GROUP_PAD * 2 : widest
}

function blockHeight(block: Block): number {
  const rowsHeight = block.rows.length * H + (block.rows.length - 1) * ROW_GAP
  return block.grouped ? rowsHeight + GROUP_PAD * 2 + GROUP_LABEL_H : rowsHeight
}

function DiagramFigure({ diagram, perRow }: { diagram: Diagram; perRow: number }) {
  const bands = diagram.columns.filter((column) => nodesIn(diagram, column.key).length > 0)
  const bandBlocks = bands.map((band) => ({ band, blocks: blocksOf(diagram, band.key, perRow) }))

  const width =
    Math.max(...bandBlocks.flatMap(({ blocks }) => blocks.map((block) => blockWidth(block)))) + PAD * 2

  let cursorY = TITLE_H + 6
  const bandLabelY = new Map<string, number>()
  const blockTops = new Map<string, number[]>()

  for (const { band, blocks } of bandBlocks) {
    bandLabelY.set(band.key, cursorY + 14)
    cursorY += BAND_LABEL_H
    const tops: number[] = []
    for (const block of blocks) {
      tops.push(cursorY)
      cursorY += blockHeight(block) + 12
    }
    blockTops.set(band.key, tops)
    cursorY += BAND_GAP - 12
  }
  const height = cursorY - BAND_GAP + PAD

  return (
    <figure className="canvas">
      <div className="canvasScroll">
        <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label={`${diagram.title}：${diagram.question}`}>
          <text className="diagramTitle" x={PAD} y={22}>
            {diagram.title}
          </text>

          {bandBlocks.map(({ band, blocks }) => {
            const tops = blockTops.get(band.key)!
            return (
              <g key={band.key}>
                <text className="bandLabel" x={PAD} y={bandLabelY.get(band.key)!}>
                  {band.label}
                </text>

                {blocks.map((block, blockIndex) => {
                  const top = tops[blockIndex]
                  const blockW = blockWidth(block)
                  const left = (width - blockW) / 2

                  return (
                    <g key={`${band.key}-${blockIndex}`}>
                      {block.grouped ? (
                        <>
                          <rect
                            className="groupBox"
                            x={left}
                            y={top}
                            width={blockW}
                            height={blockHeight(block)}
                            rx={16}
                          />
                          <text className="groupLabel" x={left + GROUP_PAD} y={top + 18}>
                            {block.label}
                          </text>
                        </>
                      ) : null}

                      {block.rows.flatMap((row, rowIndex) => {
                        const rowW = row.length * W + (row.length - 1) * GAP
                        const startX = left + (blockW - rowW) / 2
                        const innerTop = top + (block.grouped ? GROUP_PAD + GROUP_LABEL_H : 0)
                        const y = innerTop + rowIndex * (H + ROW_GAP)
                        return row.map((node, index) => {
                          const x = startX + index * (W + GAP)
                          return (
                            <g key={node.id}>
                              <rect
                                className={`node node--${node.style ?? 'solid'}`}
                                x={x}
                                y={y}
                                width={W}
                                height={H}
                                rx={13}
                              />
                              <text className="nodeName" x={x + W / 2} y={y + H / 2 - 3} textAnchor="middle">
                                {node.name}
                              </text>
                              {node.meta ? (
                                <text className="nodeMeta" x={x + W / 2} y={y + H / 2 + 17} textAnchor="middle">
                                  {node.meta}
                                </text>
                              ) : null}
                            </g>
                          )
                        })
                      })}
                    </g>
                  )
                })}
              </g>
            )
          })}
        </svg>
      </div>
    </figure>
  )
}

export default function App() {
  const target = architecture('provider')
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
