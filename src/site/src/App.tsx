import "./App.css";

const FEATURES = [
  {
    name: "创建应用",
    description: "用自然语言描述需求，AI 自动生成结构声明与页面，得到能打开、能操作的应用。",
  },
  {
    name: "修改应用",
    description: "对页面、功能或业务逻辑提反馈，AI 读取当前应用并修改，草稿预览立即更新。",
  },
  {
    name: "运行应用",
    description: "在线预览草稿，确认后发布，生成可以分享给真实用户的访问链接。",
  },
];

const FOUNDATION = [
  {
    name: "Provider",
    description: "保存代码库（源码与 app.yaml）与应用（引用、状态、发布快照），承接 AI 对话与写回。",
  },
  {
    name: "Runner",
    description: "让应用真正运行起来，提供结构校验、表单/表格视图与记录存储；自包含，不依赖办公云。",
  },
  {
    name: "CLI",
    description: "供 AI Agent 创建、拉取、校验、运行和发布应用；push 只写草稿，publish 单独动作。",
  },
];

function App() {
  return (
    <div className="app">
      <header className="hero">
        <h1>编程云</h1>
        <p className="tagline">AI 写应用，用户提要求，应用能运行。</p>
        <p className="positioning">
          不用先学编程，也不用自己搭数据层和托管。说出你想要的应用，AI 生成结构声明与页面；
          你继续提要求，它继续改；确认后发布，把链接发给真实用户使用。
        </p>
        <div className="ctaRow">
          <a className="cta" href="https://lite.code.cloud.quanttide.com" target="_blank" rel="noreferrer">
            打开 Lite 开始 →
          </a>
          <a
            className="cta cta--secondary"
            href="https://github.com/quanttide/qtcloud-code/tree/main/docs"
            target="_blank"
            rel="noreferrer"
          >
            阅读文档
          </a>
        </div>
      </header>

      <section>
        <h2>三个核心功能</h2>
        <div className="grid three">
          {FEATURES.map((feature) => (
            <div className="item" key={feature.name}>
              <h3>{feature.name}</h3>
              <p>{feature.description}</p>
            </div>
          ))}
        </div>
      </section>

      <section>
        <h2>底层怎么撑起来</h2>
        <p className="sectionLead">
          编程云只保留两个基本概念：<strong>代码库</strong>保存源码与结构声明（app.yaml），
          <strong>应用</strong>引用代码库并负责运行、发布与记录归属。普通用户只看到应用，不接触代码库与文件树。
        </p>
        <div className="grid three">
          {FOUNDATION.map((item) => (
            <div className="item" key={item.name}>
              <h3>{item.name}</h3>
              <p>{item.description}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="install">
        <h2>开始使用</h2>
        <p>
          <strong>用户：</strong>
          <a href="https://lite.code.cloud.quanttide.com" target="_blank" rel="noreferrer">
            打开编程云 Lite
          </a>
          ，登录后创建应用、描述需求、预览并发布。
        </p>
        <p>
          <strong>AI Agent / 开发者：</strong>安装命令行工具
          <code>cargo install qtcloud-code-cli</code>，用 <code>qtcloud-code app create class-manager --title "班级管理"</code>
          创建应用，再 pull / validate / push / run / publish。
        </p>
        <p>
          <strong>文档：</strong>
          <a
            href="https://github.com/quanttide/qtcloud-code/tree/main/docs"
            target="_blank"
            rel="noreferrer"
          >
            intro / user-guide / dev-guide / api-references
          </a>
          ；MVP 验收：用户提出「做一个班级管理应用」，AI 生成可以管理班级、登记学员、查询记录的应用，并发布给真实用户使用。
        </p>
      </section>

      <footer>
        <p>编程云 · code.cloud.quanttide.com</p>
      </footer>
    </div>
  );
}

export default App;
