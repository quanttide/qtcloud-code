import { useEffect, useState } from 'react'
import { architecture, nodesIn } from './models/architecture'
import type { Diagram, Node } from './models/architecture'

/**
 * 只靠分层表达：一层一段，段序即依赖方向，层内不画连线。
 * 同一层里属于不同产品线的客户端，用虚线框分区。
 * 每个节点三行：中文名 / 括号真名 / 一句通俗解释；域名与接口只进悬停（<title>）。
 */
const W = 210
const H = 92

/** 行数 → 各行相对盒顶的 y 偏移 */
const LINE_OFFSETS: Record<number, number[]> = {
  1: [46],
  2: [34, 66],
  3: [26, 47, 73],
}

type Line = { text: string; cls: string }

/** 中文名与括号真名分两行画，解释另起一行 */
function linesOf(node: Node): Line[] {
  const cut = node.name.indexOf('（')
  const lines: Line[] =
    cut > 0
      ? [
          { text: node.name.slice(0, cut), cls: 'nodeName' },
          { text: node.name.slice(cut), cls: 'nodeEn' },
        ]
      : [{ text: node.name, cls: 'nodeName' }]
  if (node.detail) lines.push({ text: node.detail, cls: 'nodeDetail' })
  return lines
}
const GAP = 26
const ROW_GAP = 20
const GROUP_PAD = 14
const GROUP_LABEL_H = 24
const BAND_LABEL_H = 24
const BAND_GAP = 42
const TITLE_H = 34
const PAD = 16
/** 同层里两个分组框之间的水平间距 */
const BLOCK_GAP = 32

/** 分组框每行最多几个：四组排两列网格——保持并列，不读成层级 */
const BLOCKS_PER_ROW = 2

/** 组内每行节点数按窗口分档：窄屏一个、中屏两个、宽屏四个（每组一行） */
function perRowFor(viewport: number): number {
  if (viewport < 760) return 1
  if (viewport < 1600) return 2
  return 4
}

function usePerRow(): number {
  const [perRow, setPerRow] = useState(() =>
    typeof window === 'undefined' ? 4 : perRowFor(window.innerWidth),
  )
  useEffect(() => {
    const onResize = () => setPerRow(perRowFor(window.innerWidth))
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

/** 分组框按每行 BLOCKS_PER_ROW 个折行 */
function blockRows(blocks: Block[]): Block[][] {
  const rows: Block[][] = []
  for (let index = 0; index < blocks.length; index += BLOCKS_PER_ROW) {
    rows.push(blocks.slice(index, index + BLOCKS_PER_ROW))
  }
  return rows
}

function rowWidth(row: Block[]): number {
  return row.reduce((sum, block) => sum + blockWidth(block), 0) + (row.length - 1) * BLOCK_GAP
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
  // 未分组的层（从哪进 / 谁在干活 / 背后靠谁）节点恒排一行：
  // 它们是同一层的并列应用，折行会读成先后流程
  if (rest.length > 0) blocks.push({ grouped: false, rows: [rest] })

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

  // 分组框排两列网格：层内是并列关系，堆成一竖列会读成层级
  const width =
    Math.max(...bandBlocks.flatMap(({ blocks }) => blockRows(blocks).map(rowWidth))) + PAD * 2

  let cursorY = TITLE_H + 6
  const bandLabelY = new Map<string, number>()
  const blockTops = new Map<string, number[]>()
  const blockLefts = new Map<string, number[]>()

  bandBlocks.forEach(({ band, blocks }) => {
    bandLabelY.set(band.key, cursorY + 14)
    cursorY += BAND_LABEL_H
    const tops: number[] = []
    const lefts: number[] = []
    for (const row of blockRows(blocks)) {
      let x = (width - rowWidth(row)) / 2
      for (const block of row) {
        lefts.push(x)
        tops.push(cursorY)
        x += blockWidth(block) + BLOCK_GAP
      }
      cursorY += Math.max(...row.map(blockHeight)) + 12
    }
    blockTops.set(band.key, tops)
    blockLefts.set(band.key, lefts)
    cursorY += BAND_GAP - 12
  })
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
            const lefts = blockLefts.get(band.key)!
            return (
              <g key={band.key}>
                <text className="bandLabel" x={PAD} y={bandLabelY.get(band.key)!}>
                  {band.label}
                </text>

                {blocks.map((block, blockIndex) => {
                  const top = tops[blockIndex]
                  const blockW = blockWidth(block)
                  const left = lefts[blockIndex]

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
                          const lines = linesOf(node)
                          const offsets = LINE_OFFSETS[lines.length]
                          return (
                            <g key={node.id}>
                              {node.meta ? <title>{node.meta}</title> : null}
                              <rect
                                data-id={node.id}
                                className={`node node--${node.style ?? 'solid'}`}
                                x={x}
                                y={y}
                                width={W}
                                height={H}
                                rx={13}
                              />
                              {lines.map((line, lineIndex) => (
                                <text
                                  key={line.cls}
                                  className={line.cls}
                                  x={x + W / 2}
                                  y={y + offsets[lineIndex]}
                                  textAnchor="middle"
                                >
                                  {line.text}
                                </text>
                              ))}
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
