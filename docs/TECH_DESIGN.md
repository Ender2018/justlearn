# 技术方案设计文档（Tech Design）

> 对应需求文档：[PRD.md](./PRD.md)  
> 适用范围：Phase 1（MVP 本地预生成与预览）→ Phase 2（静态托管过渡）→ Phase 3（VPS + Go + GPT 动态解析与对话微调）

---

## 1. 总体架构与演进设计

本方案的核心思想是 **“统一契约、插件化渲染、接口先行、平滑演进”**：
* **Phase 1（MVP）**：数据由 AI 助手在本地按统一 JSON Schema 预生成并落盘；前端纯静态模块化渲染；Go 提供本地预览服务与数据 Schema 校验器。
* **Phase 2（过渡）**：将 `web/` 与 `data/` 直接托管到 GitHub Pages 或 Cloudflare Pages，零后端运维。
* **Phase 3（完整版）**：在现有 Go 工程中启用 `fetcher`（抓取）、`llm`（GPT 生成/微调）与 `api`（在线解析 + SSE + 鉴权）模块，编译为单个 Go 二进制部署到 VPS，前端只需打开已预留的入口按钮即可无缝升级。

```mermaid
flowchart TB
    subgraph Client["前端层 (web/ · Vite + Vue 3 + TypeScript + Tailwind)"]
        Index["HomeView.vue<br/>目录 / 筛选 / 状态"]
        Viewer["NoteView.vue<br/>模块化阅读器"]
        Registry["Section Registry<br/>tldr | diagram | concepts | quiz"]
        Viewer --> Registry
    end

    subgraph Data["数据层 (data/ · Phase 1~2 静态文件 / Phase 3 + SQLite)"]
        IndexJSON["data/index.json"]
        NoteJSON["data/notes/{slug}/note.json"]
        SourceMD["data/notes/{slug}/source.md"]
    end

    subgraph GoBackend["Go + Gin 服务层 (cmd/ & internal/)"]
        StaticSrv["Phase 1: 本地静态预览 & Schema 校验"]
        APISrv["Phase 3: Gin HTTP API + SSE + 鉴权"]
        Fetcher["Phase 3: Fetcher (Jina 优先 / go-trafilatura 兜底)"]
        LLM["Phase 3: OpenAI Go SDK (GPT Structured Outputs)"]
        Store["NoteStore 接口 (FileStore -> SQLiteStore)"]
        APISrv --> Fetcher --> LLM --> Store
    end

    Index -->|fetch| IndexJSON
    Viewer -->|fetch| NoteJSON
    StaticSrv -.->|本地预览| Client
    StaticSrv -.->|读写校验| Data
    Store -->|持久化| Data
```

---

## 2. 技术路线选型与决策理由

| 维度 | 最终选型 | 备选方案 | 选型决策理由 |
| :--- | :--- | :--- | :--- |
| **后端框架** | **Go + Gin** | Go 标准库 `net/http` / Chi / Echo | Gin 生态完善、路由分组/参数绑定/中间件开箱即用，与 Go 开发者日常工程习惯最贴合；Phase 3 编写 REST + SSE + 鉴权接口效率极高。 |
| **前端技术栈** | **Vite + Vue 3 + TypeScript + Tailwind CSS + Mermaid** | 原生 ES Modules + CDN / Astro | Vite 打包产物 `dist/` 本身是纯静态文件，完美兼容 Phase 2（GitHub/CF Pages）与 Phase 3（Go `//go:embed` 单二进制）；组件化响应式状态让 Phase 3 的对话微调抽屉、局部热更新与酷炫 UI 极其丝滑。 |
| **数据存储** | **Phase 1~2: 本地静态 JSON/MD**<br>**Phase 3: 文件 + SQLite (`modernc.org/sqlite`)** | PostgreSQL / MySQL | 静态文件天然支持 Git 版本管理与静态托管；Phase 3 引入纯 Go 无 CGO 的 SQLite 驱动，保持单二进制交叉编译能力，运维复杂度接近于零。 |
| **网页抓取（P3）** | **Jina Reader (`r.jina.ai`) 优先 + `go-trafilatura` + `html-to-markdown` 本地兜底** | Playwright / `go-readability` | Jina 免费额度高（无 Key 20 RPM，免费 Key 500 RPM + 10M Token）且自带无头渲染 JS；`go-trafilatura` 采用通用启发式打分算法（无需按网站写 DOM 规则）作为离线/限流兜底，避免低配 VPS 常驻 Chromium。 |
| **大模型接入（P3）** | **OpenAI 官方 Go SDK (`openai/openai-go`) + Structured Outputs** | 手写 HTTP + 正则提取 JSON | GPT 支持严格的 JSON Schema Structured Outputs，能保证生成的 `note.json` 100% 符合字段约束，避免前端渲染崩坏。 |
| **反向代理（P3）** | **Caddy（或 Nginx）** | 手动配 Certbot 证书 | Caddy 一行配置自动签发并续期 HTTPS 证书，反向代理 Go 服务最省心。 |

---

## 3. 代码目录结构设计

```text
JustTry/
├── cmd/
│   └── server/
│       └── main.go                 # 统一入口：支持 -mode=preview (MVP) / -mode=api (P3) 及 -validate 校验
├── internal/
│   ├── schema/
│   │   ├── note.go                 # 核心数据结构定义 (NoteIndex, Note, Section 及各模块 Payload)
│   │   └── validate.go             # JSON Schema 强校验（防止数据缺字段或索引不一致）
│   ├── store/
│   │   ├── store.go                # NoteStore 接口定义 (List, Get, Save, RebuildIndex)
│   │   └── filestore.go            # Phase 1~2 实现：基于 data/ 目录的文件读写与索引重建
│   ├── server/
│   │   ├── router.go               # HTTP 路由注册（静态文件托管 + P3 API 占位）
│   │   └── middleware.go           # CORS、日志、开发态禁用缓存、P3 鉴权中间件
│   ├── fetcher/                    # [Phase 3 预留] 网页抓取与清洗接口
│   │   └── fetcher.go              # Fetcher 接口定义 (Jina / Readability)
│   └── llm/                        # [Phase 3 预留] GPT 生成与局部微调接口
│       └── generator.go            # Generator 接口 (GenerateNote / RefineSection)
├── data/                           # 笔记数据仓库（Git 追踪，静态托管时随 web 一起发布）
│   ├── index.json                  # 全局目录索引
│   └── notes/
│       └── chapter-2-routing/
│           ├── source.md           # 原始清洗后的 Markdown
│           └── note.json           # 结构化交互学习数据
├── web/                            # Vue 3 + Vite + TypeScript + Tailwind 前端工程
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts              # 开发态代理 /data 与 /api，打包输出纯静态 dist/
│   └── src/
│       ├── main.ts
│       ├── App.vue                 # 顶栏、主题切换与路由视图
│       ├── router.ts               # Hash 路由（天然兼容 GitHub/CF Pages 静态托管）
│       ├── styles/theme.css        # 深空暗黑 / 浅色双主题语义变量与微光动效
│       ├── types/note.ts           # 与 Go schema 一致的 TypeScript 类型定义
│       ├── utils/
│       │   ├── storage.ts          # localStorage 封装（测验进度、主题偏好）
│       │   └── markdown.ts         # 根据 note.json 一键导出提炼版 Markdown
│       ├── views/
│       │   ├── HomeView.vue        # 首页：搜索、标签/状态筛选、笔记卡片网格
│       │   └── NoteView.vue        # 阅读页：吸顶进度栏、左侧动态目录、插槽区、上下篇
│       └── components/sections/    # 【核心扩展点】模块化渲染组件
│           ├── registry.ts         # 模块注册表：type -> Vue Component
│           ├── TldrSection.vue     # 模块 1：30 秒速览卡
│           ├── DiagramSection.vue  # 模块 2：Mermaid 流程图（主题同步 + 全屏缩放）
│           ├── ConceptsSection.vue # 模块 3：折叠概念卡 + 对比表格 + 全部展开/收起
│           └── QuizSection.vue     # 模块 4：随堂自测（即时判题、解析、得分联动）
├── docs/
│   ├── PRD.md                      # 项目需求文档
│   └── TECH_DESIGN.md              # 本文档
├── go.mod
└── README.md
```

---

## 4. 核心数据契约设计（易扩展 Schema）

采用 **`sections[]` 有序区块数组** 而非写死顶层字段，是实现“未来轻松调整/增删模块”以及“Phase 3 局部对话微调”的关键。

### 4.1 目录索引：`data/index.json`

```json
{
  "schema_version": "1.0",
  "updated_at": "2026-12-24T14:50:00+08:00",
  "items": [
    {
      "slug": "chapter-2-routing",
      "title": "第 2 章：路由模式（Routing）",
      "tl_dr": "让 Agent 从固定线性流水线进化为“先看懂意图、再动态分流给专家子智能体”。",
      "source_url": "https://adp.xindoo.xyz/bilingual/Chapter%202_%20Routing/",
      "source_domain": "adp.xindoo.xyz",
      "tags": ["AI Agent", "设计模式"],
      "reading_minutes": 3,
      "quiz_count": 3,
      "accent": "indigo",
      "created_at": "2026-12-24"
    }
  ]
}
```

### 4.2 单篇笔记：`data/notes/<slug>/note.json`

```json
{
  "schema_version": "1.0",
  "slug": "chapter-2-routing",
  "title": "第 2 章：路由模式（Routing）",
  "source_url": "https://adp.xindoo.xyz/bilingual/Chapter%202_%20Routing/",
  "source_domain": "adp.xindoo.xyz",
  "tags": ["AI Agent", "设计模式"],
  "reading_minutes": 3,
  "accent": "indigo",
  "created_at": "2026-12-24",
  "sections": [
    {
      "id": "sec-tldr",
      "type": "tldr",
      "nav_label": "30 秒速览",
      "payload": {
        "headline": "让 Agent 从固定线性流水线进化为动态意图分流。",
        "takeaways": [
          "突破 Prompt Chaining 的线性限制，引入条件逻辑",
          "先分类意图，再路由至专用工具或 Sub-agent",
          "必须设计“澄清引导”兜底分支应对模糊输入"
        ]
      }
    },
    {
      "id": "sec-diagram",
      "type": "diagram",
      "nav_label": "流程图",
      "payload": {
        "engine": "mermaid",
        "caption": "客服机器人 Routing 动态分流流程",
        "code": "flowchart TD\n  A[用户输入] --> B{Router 意图仲裁}\n  B -->|查订单| C[订单 Sub-agent]\n  B -->|问产品| D[产品目录 RAG]\n  B -->|报故障| E[技术排查链]\n  B -->|意图不明| F[澄清引导]"
      }
    },
    {
      "id": "sec-concepts",
      "type": "concepts",
      "nav_label": "核心概念",
      "payload": {
        "items": [
          {
            "title": "为什么第 1 章的 Prompt Chaining 不够用？",
            "summary": "线性流水线无法处理充满不确定性的真实用户输入。",
            "points": ["固定步骤 A → B → C 缺乏分支能力", "面对多业务入口时必须先判断再行动"],
            "table": {
              "headers": ["维度", "Prompt Chaining", "Routing"],
              "rows": [
                ["控制流", "固定线性顺序", "动态条件分支"],
                ["适用场景", "翻译→润色→排版", "综合客服、多工具调度"]
              ]
            }
          }
        ]
      }
    },
    {
      "id": "sec-quiz",
      "type": "quiz",
      "nav_label": "随堂自测",
      "payload": {
        "questions": [
          {
            "id": "q1",
            "question": "Routing（路由）模式最核心解决的是什么问题？",
            "options": [
              "让大模型生成更长的文本",
              "根据输入或状态动态选择不同的后续处理路径",
              "强制所有任务按固定顺序一步步执行"
            ],
            "answer_index": 1,
            "explanation": "路由引入了条件逻辑，使系统能根据意图动态分流至专家链路。"
          }
        ]
      }
    }
  ]
}
```

> **如何做到“后续轻松调整模块”？**  
> 例如未来你想新增一个“交互模拟器”模块（`type: "simulator"`）：
> 1. 在 `web/js/sections/` 新建 `simulator.js` 实现 `render(section, ctx)`；
> 2. 在 `registry.js` 注册 `'simulator': renderSimulator`；
> 3. 旧笔记不含该 `type`，完全不受影响；遇到未知 `type` 时渲染器安全降级跳过并打印控制台提示。

---

## 5. 前端视觉与交互架构设计

为了达到**“清晰简洁 + 好看酷炫”**的效果，采用以下前端设计约束：

1. **CSS 变量驱动双主题（`web/css/theme.css`）**：
   * **默认深空暗黑（Dark）**：底色 `#0B0F19`，卡片半透明玻璃感 `rgba(17, 24, 39, 0.72)` + `backdrop-filter: blur(12px)`，细腻 1px 描边 `rgba(255, 255, 255, 0.08)`，主强调色采用靛蓝→青色渐变（`#6366F1` → `#22D3EE`）。
   * **高质感浅色（Light）**：柔和灰白底色 `#F8FAFC`，纯白卡片 + 轻阴影，保持高阅读对比度。
   * **主题联动 Mermaid**：切换主题时重新初始化 Mermaid 配色并无刷新重绘图表，避免暗黑模式下黑字黑底。
2. **微动效规范**：
   * 卡片 Hover：轻微上浮 `translateY(-2px)` + 边框微光高亮。
   * 左侧导航：`IntersectionObserver` 自动追踪当前阅读模块并高亮指示点。
   * Mermaid 全屏模态框：点击流程图右上角放大按钮可全屏清晰查看复杂架构图。
   * Markdown 一键导出：前端直接根据当前 `note.json` 实时拼装成干净的提炼版 Markdown 并写入剪贴板，无需额外维护一份摘要 MD 文件。

---

## 6. Phase 3 后端接口与对话微调预留设计

虽然本期不实现动态接口，但在 Go 工程中提前定义好核心接口与路由契约，避免后期重构：

### 6.1 Go 核心接口（`internal/`）

```go
// internal/store/store.go
type NoteStore interface {
    List(ctx context.Context) (*schema.NoteIndex, error)
    Get(ctx context.Context, slug string) (*schema.Note, error)
    Save(ctx context.Context, note *schema.Note, sourceMD string) error
    RebuildIndex(ctx context.Context) error
}

// internal/fetcher/fetcher.go (Phase 3)
type Fetcher interface {
    FetchMarkdown(ctx context.Context, rawURL string) (title string, markdown string, err error)
}

// internal/llm/generator.go (Phase 3)
type Generator interface {
    // 整篇生成：Markdown -> Note
    GenerateNote(ctx context.Context, rawURL, markdown string) (*schema.Note, error)
    // 局部微调：仅传入目标 Section + 用户对话指令 -> 返回更新后的 Section
    RefineSection(ctx context.Context, note *schema.Note, sectionID, instruction string) (*schema.Section, error)
}
```

### 6.2 Phase 3 REST / SSE API 规划

| 接口 | 说明 |
| :--- | :--- |
| `POST /api/v1/notes/generate` | 接收 `{ "url": "..." }`，通过 SSE 推送 `fetching → generating → saved` 进度事件；若 URL 已缓存则直接秒回 `slug`。 |
| `POST /api/v1/notes/{slug}/refine` | 接收 `{ "section_id": "sec-diagram", "instruction": "把分支画得更细一点" }`，局部调用 GPT 返回新模块 JSON 供前端实时预览。 |
| `PUT /api/v1/notes/{slug}` | 用户在微调预览满意后点击「保存」，持久化覆盖对应 `note.json` 并更新索引。 |

---

## 7. 开发与部署实施步骤

1. **Step 1（MVP 工程初始化与本地验收）**：
   * 初始化 Go 模块（`cmd/server`、`internal/schema`、`internal/store`、`internal/server`），支持本地一键预览与 JSON 校验。
   * 开发高颜值静态前端（`web/index.html`、`web/viewer.html`、`theme.css` 及 4 个模块渲染器）。
   * 以 `https://adp.xindoo.xyz/bilingual/Chapter%202_%20Routing/` 作为第 1 篇真实数据落盘，本地启动服务验收视觉与交互。
2. **Step 2（Phase 2 静态托管上线）**：
   * 推送到 GitHub 仓库；配置 GitHub Pages 或 Cloudflare Pages（发布根目录设为仓库根目录或构建脚本合并 `web/` + `data/`），绑定自定义域名过渡使用。
3. **Step 3（Phase 3 VPS 动态化升级）**：
   * 补齐 `internal/fetcher` 与 `internal/llm`（接入 GPT API Key），开放前端“粘贴 URL”与“AI 微调抽屉”，交叉编译 Linux 二进制部署到 VPS + Caddy 自动 HTTPS。
