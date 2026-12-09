import { languages, productProfile, rules } from './models/product'

function thresholdLabel(thresholds?: number[], threshold?: string) {
  if (thresholds && thresholds.length > 0) return thresholds.join(' / ')
  return threshold ?? ''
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
    </main>
  )
}
