import "./App.css";

const CAPABILITIES = [
  { name: "多语言静态分析", description: "tree-sitter 解析 + 规则引擎，支持 5 种语言" },
  { name: "增量质量检测", description: "三级阈值 MUST/SHOULD/MAY，区分阻塞、建议、可选" },
  { name: "可配置规则系统", description: "contract.yaml 按项目配置阈值和启用规则" },
  { name: "编译器级检测", description: "集成 cargo check，检测未使用变量等编译警告" },
  { name: "项目结构检测", description: "文件映射分析，检测缺少测试等项目级问题" },
  { name: "符号级代码变换", description: "tree-sitter 符号表分析 + 安全重命名（dry-run 预览）" },
];

function App() {
  return (
    <div className="app">
      <header className="hero">
        <h1>编程云</h1>
        <p className="tagline">约束驱动生成</p>
        <p className="positioning">
          约束 AI 编码交付的代码、测试、文档三者对齐且质量达标——约束定义、AI 生成、机器校验三步闭环，
          问题清单回流给 AI 直接修正，不再靠 reviewer 的经验判断。
        </p>
        <a className="cta" href="https://github.com/quanttide/qtcloud-code" target="_blank" rel="noreferrer">
          看源码 →
        </a>
      </header>

      <section className="pain">
        <h2>为什么需要约束而不是劝告</h2>
        <p>
          AI 写代码很快，但交付对不对全靠人回头看：函数越写越长、参数越加越多、改完没有测试、
          文档与代码各说一套。同一份代码两次 review，两个人给两种结论。
        </p>
        <p>
          把标准写成机器能判定的约束，代码能不能过就不再取决于谁在审——相同代码，相同结果。
        </p>
      </section>

      <section>
        <h2>能做成的六件事</h2>
        <div className="grid two">
          {CAPABILITIES.map((capability) => (
            <div className="item" key={capability.name}>
              <h3>{capability.name}</h3>
              <p>{capability.description}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="install">
        <h2>装到本机</h2>
        <p>
          <code>cargo install qtcloud-code-cli</code>
        </p>
        <p>
          提交前扫一遍 <code>qtcloud-code review src/</code>；接 CI 用 <code>review . --status</code>，
          报告写进 STATUS.md，超标即失败退出。
        </p>
      </section>

      <footer>
        <p>编程云 · code.cloud.quanttide.com</p>
      </footer>
    </div>
  );
}

export default App;
