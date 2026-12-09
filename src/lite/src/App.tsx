import { architecture, nodesOf } from './models/architecture'
import type { Architecture, Layer, Node } from './models/architecture'
import { languages, productProfile, rules } from './models/product'

function thresholdLabel(thresholds?: number[], threshold?: string) {
  if (thresholds && thresholds.length > 0) return thresholds.join(' / ')
  return threshold ?? ''
}


/** 系统构成也是图：三列分层，实线是调用关系 */
const SYSTEM_COLUMNS: { layer: Layer; label: string }[] = [
  { layer: 'access', label: '访问面' },
  { layer: 'data', label: '数据面' },
  { layer: 'support', label: '支撑' },
]

const SYSTEM_BOX = { w: 208, h: 58 }
const SYSTEM_COL_GAP = 168
const SYSTEM_ROW_GAP = 46
const SYSTEM_HEAD = 40
const SYSTEM_PAD = 12

function SystemGraph({ target }: { target: Architecture }) {
  const columns = SYSTEM_COLUMNS.map(({ layer, label }) => ({
    layer,
    label,
    nodes: nodesOf(target, layer),
  })).filter((column) => column.nodes.length > 0)

  const columnX = columns.map((_, index) => SYSTEM_PAD + index * (SYSTEM_BOX.w + SYSTEM_COL_GAP))
  const columnHeight = columns.map(
    (column) => column.nodes.length * SYSTEM_BOX.h + (column.nodes.length - 1) * SYSTEM_ROW_GAP,
  )
  const tallest = Math.max(...columnHeight)

  const placed = columns.flatMap((column, index) => {
    const offsetY = SYSTEM_HEAD + (tallest - columnHeight[index]) / 2
    return column.nodes.map((node, row) => ({
      node,
      x: columnX[index],
      y: offsetY + row * (SYSTEM_BOX.h + SYSTEM_ROW_GAP),
    }))
  })
  const at = new Map(placed.map((item) => [item.node.id, item]))

  const width = columnX[columnX.length - 1] + SYSTEM_BOX.w + SYSTEM_PAD + 72
  const height = SYSTEM_HEAD + tallest + SYSTEM_PAD
  const markerId = `system-arrow-${target.system}`

  return (
    <figure className="canvas">
      <div className="canvasScroll">
        <svg
          viewBox={`0 0 ${width} ${height}`}
          role="img"
          aria-label={`${target.title} 的系统构成：${columns.map((column) => column.label).join('、')}三列，实线由调用方指向被调用方`}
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
            <text className="colHead" key={column.layer} x={columnX[index]} y={22}>
              {column.label}
            </text>
          ))}

          {target.edges.map((edge) => {
            const from = at.get(edge.from)
            const to = at.get(edge.to)
            if (!from || !to) return null

            const sameColumn = from.x === to.x
            const rowDelta = sameColumn ? Math.round((to.y - from.y) / (SYSTEM_BOX.h + SYSTEM_ROW_GAP)) : 0

            // 同列相邻：箱底直接到箱顶
            if (sameColumn && rowDelta === 1) {
              const x = from.x + SYSTEM_BOX.w / 2
              const y1 = from.y + SYSTEM_BOX.h
              const y2 = to.y
              return (
                <path
                  key={`${edge.from}-${edge.to}`}
                  className="edge"
                  markerEnd={`url(#${markerId})`}
                  d={`M ${x} ${y1} L ${x} ${y2 - 4}`}
                />
              )
            }

            const forward = to.x > from.x
            const startX = sameColumn ? from.x + SYSTEM_BOX.w : forward ? from.x + SYSTEM_BOX.w : from.x
            const startY = from.y + SYSTEM_BOX.h / 2
            const endX = sameColumn ? to.x + SYSTEM_BOX.w : forward ? to.x : to.x + SYSTEM_BOX.w
            const endY = to.y + SYSTEM_BOX.h / 2
            const bulge = sameColumn ? 56 : 0
            const curve = sameColumn
              ? `M ${startX} ${startY} C ${startX + bulge} ${startY}, ${endX + bulge} ${endY}, ${endX + 4} ${endY}`
              : `M ${startX} ${startY} C ${(startX + endX) / 2} ${startY}, ${(startX + endX) / 2} ${endY}, ${endX + (forward ? -4 : 4)} ${endY}`

            return <path key={`${edge.from}-${edge.to}`} className="edge" markerEnd={`url(#${markerId})`} d={curve} />
          })}

          {placed.map(({ node, x, y }) => (
            <g key={node.id}>
              <rect className={`node node--${node.layer}`} x={x} y={y} width={SYSTEM_BOX.w} height={SYSTEM_BOX.h} rx={12} />
              <text className="nodeName nodeName--system" x={x + SYSTEM_BOX.w / 2} y={y + SYSTEM_BOX.h / 2 - 3} textAnchor="middle">
                {node.name}
              </text>
              <text className="nodeMeta nodeMeta--system" x={x + SYSTEM_BOX.w / 2} y={y + SYSTEM_BOX.h / 2 + 17} textAnchor="middle">
                {node.endpoint ?? node.tech}
              </text>
            </g>
          ))}
        </svg>
      </div>
      <figcaption>
        实线由调用方指向被调用方；同一列是同一层。具体调用什么见下方「谁调谁」。
        <span className="scrollHint">窄屏上左右滑动看图。</span>
      </figcaption>
    </figure>
  )
}

/** 构图注解：谁调谁 + 逐件交代职责、输入与部署 */
function SystemNotes({ target }: { target: Architecture }) {
  const nameOf = (id: string) => target.nodes.find((node) => node.id === id)?.name ?? id

  return (
    <div className="sysNotes">
      <article className="sysNote">
        <header className="sysNoteHead">
          <h3 className="sysNoteName">谁调谁</h3>
          <span className="sysNoteTag">调用关系</span>
        </header>
        <ul className="sysNoteList">
          {target.edges.map((edge) => (
            <li key={`${edge.from}-${edge.to}`}>
              {nameOf(edge.from)} → {nameOf(edge.to)}：{edge.label}
            </li>
          ))}
        </ul>
      </article>

      {SYSTEM_COLUMNS.flatMap(({ layer, label }) =>
        nodesOf(target, layer).map((node: Node) => (
          <article className="sysNote" key={node.id}>
            <header className="sysNoteHead">
              <h3 className="sysNoteName">{node.name}</h3>
              <span className="sysNoteTag">{label}</span>
            </header>
            <p className="sysNoteRole">{node.role}</p>
            <ul className="sysNoteList">
              <li>{node.tech}</li>
              {node.endpoint ? <li>入口：{node.endpoint}</li> : null}
              {node.detail ? <li>接口：{node.detail}</li> : null}
              {node.reads ? <li>输入：{node.reads}</li> : null}
              {node.deploy ? <li>部署：{node.deploy}</li> : null}
            </ul>
          </article>
        )),
      )}
      <p className="sysNoteScope">明确不在依赖范围：{target.outOfScope.join('、')}。</p>
    </div>
  )
}

export default function App() {
  const profile = productProfile()

  return (
    <main className="page">
      <header className="masthead">
        <h1>编程云</h1>
        <p className="lede">{profile.description}</p>
        <p className="meta">
          {profile.name} · v{profile.version} · {profile.capabilities.length} 项能力 ·{' '}
          {rules().length} 条规则 · {languages().length} 种语言
        </p>
      </header>

      <section>
        <h2>能力</h2>
        <p className="sectionNote">产品档案里写定的能力，规则与语言都由这些能力承载。</p>
        <div className="cards">
          {profile.capabilities.map((capability) => (
            <article className="card" key={capability.name}>
              <h3 className="cardName">{capability.name}</h3>
              <p className="cardText">{capability.description}</p>
            </article>
          ))}
        </div>
      </section>

      <section>
        <h2>检测规则</h2>
        <p className="sectionNote">阈值按 MUST / SHOULD / MAY 三档，数值为触发的门槛。</p>
        <div className="cards">
          {rules().map((rule) => (
            <article className="card" key={rule.id}>
              <div className="ruleHead">
                <span className="ruleId">{rule.id}</span>
                <span className="thresholds">{thresholdLabel(rule.thresholds, rule.threshold)}</span>
              </div>
              <p className="cardText">{rule.detection}</p>
            </article>
          ))}
        </div>
      </section>

      <section>
        <h2>支持语言</h2>
        <div className="langRow">
          {languages().map((language) => (
            <span className="lang" key={language.name}>
              <span className="langName">{language.name}</span>
              <span className="langParser">{language.parser}</span>
            </span>
          ))}
        </div>
      </section>

      <section>
        <h2>它替谁解决什么</h2>
        <div className="needs">
          {profile.needs.map((need) => (
            <article className="need" key={need.need}>
              <h3>{need.need}</h3>
              <p>{need.problem}</p>
              <p>{need.solution}</p>
            </article>
          ))}
        </div>
      </section>

      {architecture('qtclass') ? (
        <section id="system-map">
          <h2>系统构成 · {architecture('qtclass')!.title}</h2>
          <p className="sectionNote">
            {architecture('qtclass')!.summary}盘点于 {architecture('qtclass')!.asOf}。
          </p>
          <SystemGraph target={architecture('qtclass')!} />
          <SystemNotes target={architecture('qtclass')!} />
        </section>
      ) : null}
    </main>
  )
}
