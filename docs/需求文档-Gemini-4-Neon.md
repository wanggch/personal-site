# 个人网站需求与架构规划文档

> 文档版本：v1.3  
> 更新日期：2026-12-14  
> 适用范围：1 核 1G 云服务器 + SQLite 架构下的轻量级独立个人网站（中文图片创作提示词库 + 个人文章 + 友链 + 批量上传接口 + 自建埋点分析 + SEO/GEO 优化）

---

## 一、项目定位与核心边界

### 1.1 项目定位
打造一个**完全独立、简洁美观、低成本、可长期维护**的个人网站，作为个人创作与知识输出的统一门户，核心包含四大能力：
1. **中文图片创作提示词库（Prompts）**：以清晰优雅的文本卡片形式沉淀、检索与分享中文绘图提示词，支持一键复制；同时支持后台维护不对外展示的配套“文案”信息（供个人归档与社媒分发复用）。
2. **个人文章（Articles）**：以极佳的排版与阅读体验发布技术笔记、创作思路与个人随笔。
3. **友情链接与个人页（Links & About）**：展示高质量外部友链与个人简介。
4. **工程化入库与数据闭环**：支持通过 API 批量上传提示词，并内置轻量埋点与后台分析看板，同时面向传统搜索引擎（**SEO**）与生成式 AI 引擎（**GEO**）深度优化。

### 1.2 明确范围边界（不做项）
- **完全独立项目**：不依赖、不迁移、不关联本机其他历史博客项目。
- **暂不支持提示词配图上传**：当前阶段提示词为**纯中文文本形态**，不存储也不展示提示词对应的成品图片，大幅降低 1C1G 服务器的硬盘、内存与带宽消耗（架构上保持干净，不为图片处理引入额外复杂度）。
- **仅中文提示词**：提示词内容统一为中文单字段，不做多语言切换或中英双语拆分。
- **不包含评论系统**：全站不提供评论、留言板或第三方评论插件，保持页面纯粹与零反垃圾维护成本。

### 1.3 硬性资源约束
| 约束项 | 具体限制 | 架构应对原则 |
| :--- | :--- | :--- |
| **服务器配置** | 1 核 CPU、1GB 内存（低带宽、小硬盘） | 主应用进程常驻内存目标 `< 80MB`，上限 `100MB`；零外部中间件（无 Redis/MySQL/MQ）；禁止在服务器上执行前端构建。 |
| **数据库选型** | SQLite | 业务库与埋点库物理分离；开启 WAL 模式；埋点采用内存缓冲 + 定时批量事务写入；在线安全备份。 |
| **视觉与体验** | 简洁、美观、阅读友好 | 服务端直出 HTML（SSR）+ 克制的排版与留白，无臃肿 SPA 框架、无弹窗广告、极速首屏加载。 |

---

## 二、存放位置与命名规范

### 2.1 本机（macOS）目录规划

遵循“**源码、运行数据、密钥配置、数据备份彻底隔离**”原则，Git 仓库仅托管源码、文档与配置模板，不提交数据库文件、真实密钥和备份包。

| 用途 | 本机路径 | 说明 | Git 托管 |
| :--- | :--- | :--- | :---: |
| **项目根目录** | `~/wgc/06-workspace/02-ddcherry-dream/01-code/personal-site/` | 独立仓库，存放需求文档、前后端源码、迁移脚本与部署配置 | 是 |
| **文档目录** | `~/wgc/06-workspace/02-ddcherry-dream/01-code/personal-site/docs/` | 存放原始需求、需求与架构文档、接口文档与运维说明 | 是 |
| **本地运行数据** | `~/wgc/06-workspace/02-ddcherry-dream/03-data/personal-site/` | 本地开发按需创建，存放 `content.db`、`analytics.db` 与临时文件 `tmp/`，通过环境变量 `DATA_DIR` 指定 | 否 |
| **本地敏感配置** | `~/wgc/06-workspace/02-ddcherry-dream/03-data/personal-site/secrets/personal-site.env`（或本地忽略的 `.env.local`） | 存放本地管理员初始凭据、调用线上批量接口所需的地址与 API Token | 否 |
| **生产备份归档** | `~/wgc/06-workspace/02-ddcherry-dream/03-data/personal-site/backups/` | 定期从云服务器同步回本机的 SQLite 压缩备份 | 否 |

### 2.2 项目仓库内部结构规划

```text
personal-site/
├── docs/                           # 需求文档、接口设计、部署运维文档
├── cmd/                            # Go 可执行程序入口
│   └── server/                     # Web 主服务入口
├── internal/                       # 后端核心业务模块
│   ├── config/                     # 环境变量加载与校验
│   ├── database/                   # SQLite 双库初始化、PRAGMA 与迁移加载
│   ├── model/                      # 数据库模型与对外 DTO（严格隔离内部字段）
│   ├── repository/                 # 数据访问层（参数化 SQL）
│   ├── service/                    # 提示词、文章、友链、批量导入、SEO/GEO 生成、统计聚合
│   ├── handler/                    # 前台页面、公开 API、管理后台、埋点采集路由
│   ├── middleware/                 # Session 鉴权、API Token 鉴权、限流、安全头、日志
│   └── worker/                     # 埋点内存队列刷盘、每日汇总聚合、过期清理、定时备份
├── web/                            # 前端模板与静态资源
│   ├── templates/                  # SSR 页面模板（layouts / pages / admin / partials）
│   └── static/                     # 极简样式与脚本
│       ├── css/                    # 排版与主题样式（main.css / admin.css）
│       └── js/                     # 复制交互与 <2KB 自建埋点脚本（app.js / tracker.js）
├── migrations/                     # SQLite 版本化迁移脚本
│   ├── content/                    # 0001_init_content.sql ...
│   └── analytics/                  # 0001_init_analytics.sql ...
├── scripts/                        # 命令行与运维辅助脚本
│   └── backup/                     # 服务器定时备份脚本
├── deploy/                         # 生产部署模板（systemd、Caddyfile）
├── .env.example                    # 环境变量模板（不含真实密钥）
├── .gitignore
└── README.md
```

### 2.3 云服务器（1C1G）生产目录规划

```text
/opt/personal-site/                 # 应用发布目录（只读程序与模板）
├── bin/personal-site               # 本地或 CI 编译后上传的轻量二进制文件
│                                   # 模板、CSS/JS 与迁移脚本通过 Go `embed` 打包进二进制
└── .env                            # 生产环境配置（chmod 600）

/var/lib/personal-site/             # 持久化数据目录（与程序目录解耦）
├── db/
│   ├── content.db                  # 核心业务数据库（WAL 模式）
│   └── analytics.db                # 埋点与分析数据库（WAL 模式）
└── tmp/                            # 临时目录

/var/backups/personal-site/         # 每日自动一致性备份（保留最近 14 天）
/var/log/personal-site/             # 运行日志（配合 logrotate 控制大小）
```

### 2.4 行业命名规范约定

全项目统一遵守以下命名规范，避免中英文混杂或风格漂移：

| 对象类型 | 命名规范 | 示例 |
| :--- | :--- | :--- |
| **前端页面 URL** | 全小写 `kebab-case`，资源集合使用复数名词 | `/prompts`、`/prompts/{slug}`、`/articles`、`/articles/{slug}`、`/links`、`/about`、`/search` |
| **SEO / GEO 端点** | 行业标准根路径文件名 | `/robots.txt`、`/sitemap.xml`、`/rss.xml`、`/llms.txt`、`/llms-full.txt` |
| **RESTful API 路径** | `/api/v1/` 前缀 + 全小写复数资源 + `kebab-case` | `POST /api/v1/prompts/batch`、`GET /api/v1/prompts`、`POST /api/v1/analytics/events`、`GET /healthz` |
| **数据库表名** | 全小写 `snake_case`，英文复数名词 | `prompts`、`prompt_categories`、`articles`、`friend_links`、`api_tokens`、`analytics_events` |
| **数据库字段名** | 全小写 `snake_case`；主键 `id`；外键 `{singular}_id`；布尔 `is_*`；时间 `*_at`；不加内部/私有前缀，字段是否对外可见由 DTO 分层控制（见 4.1 安全红线） | `category_id`、`is_pinned`、`published_at`、`copywriting` |
| **JSON 请求/响应键** | 全小写 `snake_case`（与数据库及 API 保持一致） | `external_id`、`category_slug`、`created_at`、`copy_count` |
| **Slug 标识** | 小写字母、数字、连字符 `^[a-z0-9]+(?:-[a-z0-9]+)*$` | `film-portrait-window-light`、`sqlite-1c1g-tuning` |
| **静态与迁移文件** | 静态资源 `kebab-case`；迁移文件 `NNNN_verb_object.sql` | `0001_create_prompts_table.sql`、`site-main.css` |

---

## 三、界面美学与体验设计原则（简洁、美观）

由于提示词为纯中文文本且全站无评论干扰，**排版、留白、信息层级与微交互**是决定网站质感的核心：

1. **极简克制的视觉系统**：
   - 采用（已确认）“暖白纸面（浅色默认）+ 柔和深炭灰（支持手动/跟随系统切换暗色）”双主题，主色仅保留 1 个低饱和强调色（用于链接、激活态与复制按钮）。
   - 控制阅读区最佳行宽：文章正文区最大宽度 `680px ~ 740px`，行高 `1.75 ~ 1.85`，中文标点与中西文间距舒适自然。
   - 卡片与列表采用细腻的 `1px` 浅边框与充足内边距，摒弃厚重阴影、渐变霓虹、无意义悬浮特效。
2. **纯文本提示词的高可读卡片设计**：
   - 提示词列表采用 2~3 列自适应整齐网格（移动端单列），每张卡片聚焦四要素：**类型徽章（Tag） + 清晰标题 + 提示词正文摘录（支持 3~5 行截断并保留排版呼吸感） + 醒目的“一键复制”按钮**。
   - 点击卡片进入详情页（或展开全文），提示词正文置于独立的柔和底色文本块中，支持一键复制并给出克制的“已复制”状态反馈（按钮文案短暂切换 + 轻量提示，不弹模态框）。
3. **无干扰导航与极速交互**：
   - 顶栏仅保留核心 4~5 项：`首页`、`提示词`、`文章`、`友链`、`关于` + 轻量搜索入口。
   - 首屏零白屏，总 CSS + JS 体积控制在 `< 30KB gzipped`，移动端与桌面端体验一致。

---

## 四、详细功能需求

### 4.1 提示词模块（Prompts）

#### 1. 核心数据字段与可见性规范（重点）

严格围绕业务所需设计提示词核心字段，并明确**前后台可见边界**：

| 中文名称 | 字段名 | 类型 | 必填 | 前端/公开可见 | 说明 |
| :--- | :--- | :--- | :---: | :---: | :--- |
| **标题** | `title` | String | 是 | **展示** | 简洁概括提示词主题（如“雨夜窗边胶片感人像”），兼作 H1 与 SEO 标题来源 |
| **内容** | `content` | Text | 是 | **展示** | 纯中文图片创作提示词完整正文 |
| **类型** | `category_id`（关联 `prompt_categories`） | Int / Slug | 是 | **展示** | 提示词所属分类（如：人像摄影、国风插画、赛博场景、海报设计、产品渲染等） |
| **文案** | `copywriting` | Text | 否 | **严格禁止展示** | 提示词配套的内部文案（如社媒发布配文、分发短文案、内部备注），仅限后台查看与一键复制自用；**绝不出现在任何前台页面 HTML、公开 API、JSON-LD、RSS、Sitemap 或 `llms.txt` 中** |
| **URL 标识** | `slug` | String | 自动/指定 | 路径使用 | URL 唯一路径名。未传时自动生成 **6 位短 ID**：由小写字母与数字随机组成（如 `/prompts/p7k3x9`，约 21 亿种组合），生成时查重、重复则重新生成，生成后固定不变，修改标题不影响网址；也可在批量上传或后台中手动指定英文 slug（如 `/prompts/rainy-window-film-portrait`）；修改 slug 时旧地址写入 `slug_redirects` 并 301 跳转到新地址 |
| **摘要（可选）** | `summary` | String | 否 | SEO/GEO 使用 | 用于 Meta Description 与 AI 摘要；未填时自动从 `content` 截取清洗生成 |
| **外部唯一键** | `external_id` | String | 否 | 仅接口/后台 | 批量上传时的幂等键，避免重复导入 |
| **发布状态** | `status` | Enum | 是 | 仅 `published` 公开 | `draft`（草稿）/ `published`（已发布）/ `archived`（已归档） |

> **安全红线**：后端代码层面必须区分 `PublicPromptDTO`（不含 `copywriting` 与 `external_id`）与 `AdminPromptDTO`，从类型系统上杜绝“文案”字段被误渲染到前端或被搜索引擎/爬虫抓取。

#### 2. 前台功能
- **提示词列表页（`/prompts`）**：
  - 顶部提供简洁的**类型筛选条**（全部 + 各类型及数量）与**排序切换**（最新发布 / 最多复制 / 最多浏览）。
  - 支持关键词搜索（SQLite FTS5 `trigram` 索引；1~2 个字的短词自动退回 `LIKE` 匹配，规则见 5.3）。
  - 卡片直接提供**一键复制**按钮，无需点进详情页也能高频复用。
- **提示词详情页（`/prompts/{slug}`）**：
  - 展示面包屑（首页 > 提示词 > 类型 > 标题）、标题、类型标签、发布时间、复制次数。
  - 独立提示词正文区块 + 醒目“复制提示词”按钮。
  - 底部提供“同类型推荐提示词”（3~4 条），增强内链（利于 SEO）与访客浏览深度。

---

### 4.2 个人文章模块（Articles）

- **文章列表页（`/articles`）**：简洁的清单式或极简卡片列表，展示标题、简短摘要、分类、发布日期与预计阅读时间；支持按分类筛选与年份归档页（`/archives`）。
- **文章阅读页（`/articles/{slug}`）**：
  - 支持标准 Markdown（GFM 表格、代码块语法高亮与一键复制、引用块、列表）。
  - 桌面端右侧自动生成简洁浮动目录（TOC），移动端自动折叠。
  - 支持文章内引用站内已发布提示词（如 `{{prompt:slug}}`），自动渲染为可复制的提示词引用卡片（同样严格不暴露 `copywriting`）。预渲染的 `content_html` 中只保留占位标记，卡片在请求时按提示词的最新已发布内容渲染；被引用的提示词下架或删除后，该位置不显示卡片。
  - 底部展示上一篇/下一篇导航。
  - **无评论区**。

---

### 4.3 友链与辅助页面（Links & Pages）

- **友链页（`/links`）**：
  - 按分组有序展示友链卡片（站点名、一句话简介、域名/链接，头像可省略或采用极简首字图标/可选外链图标，避免外链破图破坏美观）。
  - 外链统一添加 `target="_blank" rel="noopener noreferrer"`，并附带 `outbound_click` 埋点统计。
  - 页面底部附“本站信息与交换友链说明”（静态展示站名、网址、简介与联系邮箱，不设易被垃圾广告刷爆的开放评论/匿名提交框）。
- **首页（`/`）**：
  - 顶部精炼个人定位区（站名 + 一两句介绍）。
  - 精选/最新提示词区（6 条卡片，直通 `/prompts`）。
  - 最新文章区（5 篇列表，直通 `/articles`）。
- **关于页（`/about`）**：支持在后台以 Markdown 维护个人介绍与联系方式。
- **全局搜索页（`/search?q=关键词`）**：同时检索已发布的中文提示词（标题与内容，**不含 `copywriting`**）与文章（标题、摘要与正文），分 Tab 展示结果。

---

### 4.4 SEO 与 GEO 专项优化设计（核心需求）

本站点面向两类流量入口同步设计：**传统搜索引擎（Google / Bing / 百度）**与**生成式 AI 引擎（ChatGPT Search / Perplexity / Claude / DeepSeek / 豆包等）**。

#### 1. SEO（搜索引擎优化）
- **全量服务端渲染（SSR）**：所有公开页面直出完整语义化 HTML5（`<header>`、`<main>`、`<article>`、`<nav>`、`<footer>`），每个页面有且仅有一个 `<h1>`，层级清晰。
- **完备的 Meta 与社交卡片**：每页自动生成独立的 `<title>`、`<meta name="description">`、`<link rel="canonical">`、Open Graph（`og:title`、`og:description`、`og:type`、`og:url`）与 Twitter Card。
- **结构化数据（JSON-LD）**：
  - 首页注入 `WebSite` + `Person` Schema。
  - 提示词详情页注入 `CreativeWork` + `BreadcrumbList` Schema（包含标题、中文内容、类型、发布/更新时间、作者信息，**绝不包含 `copywriting`**）。
  - 文章详情页注入 `BlogPosting` + `BreadcrumbList` Schema（包含标题、摘要、字数、发布/更新时间、作者）。
- **自动站点索引**：
  - `/sitemap.xml`：动态生成并缓存（内容变更时刷新），覆盖首页、列表页、全部已发布提示词与文章及 `lastmod`。
  - `/robots.txt`：声明 `Sitemap` 路径，禁止抓取 `/api/`、`/search`。**不在 robots.txt 中列出后台路径**（后台入口可自定义，列出即暴露入口），后台所有页面改为返回 `X-Robots-Tag: noindex, nofollow` 响应头。
  - `/rss.xml`：标准 RSS 2.0 订阅源（覆盖文章与可选提示词更新）。
- **Core Web Vitals 目标**：无大图拖累、无重型 JS 阻塞；移动端 LCP `< 1.5s`、CLS `< 0.05`、INP `< 200ms`；服务端处理耗时 P95 `< 80ms`（不含网络传输）。验收方式见第七章。

#### 2. GEO（生成式引擎优化）
- **标准 `/llms.txt` 与 `/llms-full.txt`**：
  - `/llms.txt`：按行业新兴标准（llmstxt.org）自动生成 Markdown 格式站点索引，清晰介绍站点主题、核心栏目（提示词库、个人文章）、以及重点公开内容链接与一句话说明，帮助大模型快速理解站点权威定位。
  - `/llms-full.txt`：汇总已发布的高质量文章摘要与公开提示词清单（受后台开关控制，且**严格过滤草稿和 `copywriting`**），降低 AI 检索器的多跳抓取成本。
- **AI 友好的干净 Markdown 输出**：
  - 公开文章与提示词详情页支持通过 `Accept: text/markdown` 请求头或 `.md` 路径后缀（如 `/articles/{slug}.md`、`/prompts/{slug}.md`）直接返回纯净 Markdown 文本（含 Frontmatter 元数据：标题、类型、发布时间、Canonical URL），提升大模型提取准确率与引用率。
  - 响应必须带 `Vary: Accept`（防止反向代理把 Markdown 缓存后返回给浏览器）和 `Link: <对应 HTML 页面 URL>; rel="canonical"`（避免与 HTML 页面被判为重复内容）；`.md` 地址不写入 `sitemap.xml`。
- **可引用性内容结构**：
  - 在模板与写作规范中鼓励文章开头提供清晰摘要（TL;DR），提示词页明确标注“类型 + 适用场景/主题 + 中文完整提示词”，使内容具备高信息密度与清晰事实归属，易于被 AI 引擎直接摘录并附带来源链接。
- **AI 爬虫精细化控制**：`robots.txt` 把 AI 爬虫分为两组，后台设置中各有一个开关：
  - **检索型**（回答用户问题时实时抓取并附来源链接）：`OAI-SearchBot`、`ChatGPT-User`、`PerplexityBot`、`Claude-SearchBot`、`Claude-User` 等，默认**允许**，这是 GEO 曝光的主要来源。
  - **训练型**（抓取内容用于模型训练）：`GPTBot`、`ClaudeBot`、`CCBot` 等，默认**允许**（已确认）。
  - `Google-Extended` 不是独立爬虫，而是控制 Google 能否把已抓取内容用于 Gemini 训练与 grounding 的 robots 令牌，归入训练型开关；关闭它不影响 Googlebot 的搜索收录。

---

### 4.5 提示词批量上传接口（核心需求）

由于暂不涉及图片上传，批量上传接口可以做到**极其干净、高性能、低内存消耗**。

#### 1. 认证与安全
- 独立 **API Token** 机制：请求头携带 `Authorization: Bearer <token>`。
- 后台签发 Token，数据库仅保存其 **SHA-256 哈希**，明文仅创建时展示一次；支持命名、权限范围（`prompts:write`）、过期时间与一键吊销。
- 内存级速率限制，防止脚本异常死循环。

#### 2. 核心接口：`POST /api/v1/prompts/batch`
- **功能**：一次批量提交 1 ~ 200 条中文提示词（支持同时写入标题、内容、类型与不对外展示的“文案”）。
- **分类指定**：每条提示词通过 `category_slug` 或 `category_name` 二选一指定类型（同时传入时以 `category_slug` 为准）；顶层参数 `auto_create_category`（默认 `false`）控制遇到不存在的类型时报错还是自动创建（自动创建时 slug 按 4.1 的规则生成 6 位短 ID，之后可在后台改为英文 slug）。
- **状态默认值**：条目未传 `status` 时使用顶层参数 `default_status`；`default_status` 也未传时默认为 `draft`，避免误发布。
- **幂等与去重策略（`on_duplicate`）**：
  - 去重依据：优先按 `external_id` 匹配，未传 `external_id` 时按 `content_hash` 匹配。`content_hash = sha256(norm(title) + "\n" + norm(content))`，其中 `norm` 为去除首尾空白并把连续空白合并为一个空格；两段之间用换行分隔，避免不同的标题与正文拼接后相同。每次新建或 `upsert` 修改标题、内容后都重新计算 `content_hash`。
  - `skip`（默认）：已存在则跳过；
  - `upsert`：存在则更新标题、内容、类型、文案等字段；
  - `error`：将该条记为冲突失败。
- **容错与试跑**：
  - 默认**逐条处理、部分成功**（返回总览统计 + 逐条成功/跳过/失败明细），也支持 `atomic: true` 开启整批事务（一条失败全部回滚）。
  - 支持 `dry_run: true` 仅做格式校验与去重检查，不写入数据库。
- **自动刷新 SEO/GEO 缓存**：批量导入产生新增/更新已发布内容后，自动标记 `sitemap.xml` 与 `llms.txt` 缓存失效并在后台刷新。

#### 3. 请求与响应示例

```json
// POST /api/v1/prompts/batch
{
  "on_duplicate": "upsert",
  "default_status": "published",
  "auto_create_category": true,
  "dry_run": false,
  "items": [
    {
      "external_id": "prompt-20261214-001",
      "slug": "rainy-window-film-portrait",
      "title": "雨夜窗边胶片感人像",
      "content": "一位东亚年轻女性站在挂满雨滴的复古木窗旁，室内暖黄色台灯与窗外冷蓝色夜色形成冷暖对比，中景肖像，35mm 胶片质感，柔和逆光，自然肤质，浅景深，电影级构图。",
      "category_name": "人像摄影",
      "copywriting": "窗外是冷雨，窗内是暖光。这组 35mm 胶片感人像提示词，直接把电影氛围感拉满。",
      "summary": "适合雨夜室内外冷暖光对比的 35mm 胶片人像中文提示词。",
      "status": "published"
    }
  ]
}
```

```json
// 200 OK
{
  "job_id": 42,
  "summary": {
    "total": 1,
    "created": 1,
    "updated": 0,
    "skipped": 0,
    "failed": 0
  },
  "results": [
    {
      "index": 0,
      "external_id": "prompt-20261214-001",
      "action": "created",
      "id": 101,
      "slug": "rainy-window-film-portrait",
      "url": "/prompts/rainy-window-film-portrait"
    }
  ]
}
```

> `job_id` 即 `import_jobs.id`，可在后台“批量导入历史”中查看该批次明细；`dry_run: true` 时不写入 `import_jobs`，响应中 `job_id` 为 `null`。

#### 4. 调用方式
- 本项目只提供上述 HTTP 接口，**不提供本地导入工具，也不导入历史提示词文件**。调用方（自己的脚本、AI 工作流等）自行组装 JSON 请求，单次超过 200 条时由调用方分批提交。
- 建议调用方为每条提示词传入固定不变的 `external_id`：之后修改正文再以 `on_duplicate=upsert` 提交时能准确更新原记录，而不是按 `content_hash` 判断为新提示词重复写入。
- 项目在 `docs/` 中提供接口文档与一份可直接运行的 `curl` 调用示例。

---

### 4.6 埋点采集与后台分析系统（核心需求）

#### 1. 埋点事件体系
| 事件名 (`event_type`) | 触发场景 | 关键属性 | 业务洞察 |
| :--- | :--- | :--- | :--- |
| `page_view` | 公开页面浏览（前端脚本上报，只统计执行 JS 的真实浏览器） | `path`, `page_type` (`home`/`prompt`/`article`/`links`/`about`/`search`), `target_id`, `referrer_domain`, `utm_source`, `device_type` | 全站 PV/UV、各栏目热度、外部来源与 AI 引擎引流情况（如来自 `chatgpt.com`、`perplexity.ai`、`google.com` 等 Referrer） |
| `prompt_copy` | 点击复制提示词 | `target_id` (`prompt_id`), `source_page` (`list`/`detail`) | **核心转化指标**：衡量哪些提示词最受欢迎以及列表页 vs 详情页的复制转化 |
| `article_engage` | 文章页离开或隐藏时 | `target_id` (`article_id`), `duration_sec`, `scroll_depth` (`25`/`50`/`75`/`100`) | 评估文章真实阅读时长与完读率 |
| `site_search` | 执行关键词搜索（点击类型筛选不计入，避免污染零结果统计） | `keyword`（截断至 64 字）, `result_count` | 洞察访客需求与“零结果搜索词”内容缺口 |
| `outbound_click` | 点击友链或外链 | `target_id` (`friend_link_id`), `target_url` | 统计给各友链带去的出站点击量 |

#### 2. 轻量采集、隐私友好与抗刷设计
- **前端脚本**：原生 JS（`< 2KB gzipped`），延迟异步加载，零依赖；离开页事件用 `navigator.sendBeacon()` 发送至 `POST /api/v1/analytics/events`。
- **无 Cookie 隐私合规 UV**：服务端每天生成一个随机 `daily_salt`，以 `sha256(daily_salt + ip + user_agent)[:16]` 作为当日匿名访客标识 `visitor_hash`，不存明文 IP，无需 Cookie 授权弹窗。`daily_salt` 持久化到 `analytics.db` 的 `daily_salts` 表：进程重启后沿用当天盐值，避免同一访客当天被重复计为新 UV；跨天后删除旧盐，使历史哈希无法再与 IP 关联。
- **精准去噪**：
  - 埋点接口过滤常见搜索引擎与监控 Bot UA，防止无头浏览器混入人类 PV/UV。
  - **爬虫抓取统计走服务端**：搜索引擎与 AI 爬虫基本不执行 JS，前端埋点统计不到。由服务端中间件按 UA 识别爬虫请求，在内存中按“日期 + 爬虫名”累加，随埋点一起批量写入 `daily_crawler_metrics`，用于评估 SEO/GEO 抓取活跃度，不混入 PV/UV。
  - 管理员登录会话自动排除埋点，避免自己维护内容污染数据。
  - 同一 `visitor_hash` 短时间（如 30 秒内）重复复制同一提示词只计 1 次有效复制。
- **1C1G 高性能写入**：
  - 埋点请求进入进程内有界队列后立即返回 `204 No Content`（耗时 `< 2ms`）。
  - 单后台协程每 **5 秒**或累积 **50 条**执行一次事务批量写入 `analytics.db`，彻底消除 `SQLITE_BUSY` 写锁问题；进程优雅退出时自动 flush。
  - **内容计数回写**：`prompts.view_count`、`prompts.copy_count`、`articles.view_count` 是供前台排序和展示用的冗余计数，不在每次请求时写 `content.db`。写入协程在内存中按内容 ID 累加通过去噪的有效事件，每 **60 秒**用一个事务批量执行 `UPDATE ... SET view_count = view_count + ?` 回写；进程异常退出最多丢失 60 秒增量。后台提供“重算计数”操作，按日统计表与当天明细校正。
  - 每日凌晨 02:00 定时任务聚合前一天数据到日统计表，原始明细表 `analytics_events` 仅保留 **60 天**并定期清理回收空间。

#### 3. 后台分析看板（Admin Analytics）
- **时间维度切换**：今日 / 昨日 / 近 7 天 / 近 30 天 / 近 90 天 / 自定义区间。
- **核心指标卡片**：PV、UV、提示词总复制次数、复制转化率、文章阅读量、友链出站点击数（带环比变化）。
  - **复制转化率口径**：全站 = 当期有过 `prompt_copy` 的 UV ÷ 当期总 UV；单条提示词 = 在该详情页发生复制的 UV ÷ 该详情页 UV。均按 UV 计算，不会超过 100%。列表页复制单独显示为“列表复制数”，不计入单条转化率。
- **趋势图**：按小时（今日）或按天展示 PV、UV、提示词复制趋势（轻量 SVG 或按需加载极简图表库）。
- **业务排行榜**：
  - 提示词 Top 20（支持按浏览量、复制量、复制转化率排序，并可在后台一键查看/复制高转化提示词对应的内部 `copywriting` 配套文案用于分发）。
  - 文章 Top 20（浏览量、平均阅读时长、完读率）。
  - 热门搜索词 & 零结果搜索词 Top 20。
  - 流量来源排行（单独高亮搜索引擎与 AI 搜索引擎来源，直观验证 SEO/GEO 成效）。
  - 友链点击排行与设备/浏览器分布。

---

### 4.7 后台管理系统（Admin Panel）

- **安全认证**：单管理员账号（Argon2id/Bcrypt 密码哈希 + `HttpOnly`/`Secure`/`SameSite=Lax` Session Cookie + 登录失败退避限流），支持环境变量自定义后台入口路径。
- **核心管理功能**：
  - **提示词管理**：列表检索（支持按标题、类型、**文案 `copywriting`**、状态筛选）、单条新建/编辑、后台便捷一键复制配套文案、批量上下架/改类型、查看批量导入历史与失败明细。
  - **提示词类型管理**：增删改类型名称、规范 Slug、排序权重。
  - **文章管理**：Markdown 编辑器与实时预览、草稿/发布管理、SEO 摘要与 Slug 配置。
  - **友链管理**：增删改、分组与排序管理、一键检测友链 HTTP 可用性。
  - **数据分析看板**：完整呈现上述埋点与 GEO/SEO 来源洞察。
  - **系统配置与运维**：站点基本信息（站名、简介、页脚、关于页正文）、API Token 管理、AI 爬虫与 `llms.txt` 开关、服务器内存/磁盘/DB 体积状态查看、**一键下载数据库一致性备份**。

---

## 五、技术选型与 1C1G 性能优化

### 5.1 后端技术栈（已确认：Go）

| 组成 | 选型 | 说明 |
| :--- | :--- | :--- |
| **语言与运行方式** | Go，单个静态二进制 | 常驻内存约 20 ~ 40 MB，无运行时依赖；在本机交叉编译出 `linux/amd64` 二进制后上传，服务器上不做任何构建 |
| **HTTP 路由** | 标准库 `net/http`（Go 1.22+ 支持按方法与路径参数路由），需要中间件组合时引入 Chi | 依赖越少越好 |
| **页面模板** | 标准库 `html/template` | 默认转义输出，防 XSS |
| **SQLite 驱动** | `modernc.org/sqlite`（纯 Go 实现） | 不需要 CGO，交叉编译最简单；内置 FTS5，满足 5.3 的 `trigram` 检索 |
| **Markdown 渲染** | `goldmark`（含 GFM 扩展） | 文章预渲染为 HTML；代码高亮在渲染时完成，前台不加载高亮 JS |
| **反向代理** | Caddy | 自动 HTTPS、Gzip/Brotli 压缩、静态资源缓存头 |

### 5.2 1C1G 内存与运行预算
- Linux 精简系统：~180 MB
- Caddy 反向代理（自动 HTTPS + Gzip/Brotli 压缩 + 静态缓存）：~25 MB
- 主应用进程（含 SQLite Cache 与埋点队列）：~30 ~ 80 MB
- **总计日常占用 ~235 ~ 285 MB**，保持 70% 左右可用内存余量，并配置 1GB Swap 兜底防异常 OOM。

### 5.3 SQLite 生产配置与中文检索
- **启动 PRAGMA**：
  ```sql
  PRAGMA journal_mode = WAL;
  PRAGMA synchronous = NORMAL;
  PRAGMA busy_timeout = 5000;
  PRAGMA foreign_keys = ON;
  PRAGMA temp_store = MEMORY;
  PRAGMA cache_size = -16000;
  ```
- **连接池**：每个库写连接 `MaxOpenConns = 1`，读连接 `MaxOpenConns = 4`。
- **中文全文检索**：使用 SQLite 内置的 **`FTS5` + `trigram` 分词器**（SQLite 3.34+，无需第三方中文分词扩展）。`trigram` 以 3 个字符为最小索引单元，因此：
  - 关键词 ≥ 3 个字符：走 `MATCH` 索引检索，按 `bm25()` 排序。
  - 关键词为 1~2 个字符（中文常见的“人像”“国风”“海报”等）：`MATCH` 无法命中，自动退回对已发布内容的 `LIKE '%词%'` 扫描。个人站数据量在万条以内，扫描仍在毫秒级。
  - 多个关键词以空格分隔时按 AND 组合，每个词各自按上述规则处理。
- **在线安全备份**：
  - 服务器每日凌晨 03:00 对 `content.db` 与 `analytics.db` 分别执行 `VACUUM INTO` 生成一致性快照，执行 `PRAGMA integrity_check` 校验后 gzip 压缩，存入 `/var/backups/personal-site/`，保留最近 14 天。校验失败时在后台系统状态中告警。严禁直接复制正在写入的数据库与 WAL 文件。
  - 本机每日由 `launchd` 定时任务执行 `rsync`，使用只允许只读拉取该目录的 SSH 密钥（如服务器端配置 `rrsync -ro`），把备份同步到本机备份归档目录（见 2.1），本机保留最近 90 天。

### 5.4 部署前置条件
- **无需 ICP 备案**：云服务器位于中国大陆以外，不需要办理 ICP 备案和公安联网备案，页脚不显示备案号，域名解析生效后即可上线。
- **域名与 HTTPS**：域名解析到服务器后，由 Caddy 自动申请并续期 HTTPS 证书。

---

## 六、数据库概念设计（行业规范命名）

### 6.1 核心业务库：`content.db`

| 表名 | 核心字段 | 说明 |
| :--- | :--- | :--- |
| `prompt_categories` | `id`, `name` (UNIQUE), `slug` (UNIQUE), `description`, `sort_order`, `created_at`, `updated_at` | 提示词类型表 |
| `prompts` | `id`, `external_id` (UNIQUE), `slug` (UNIQUE), `title`, `content`, `category_id` (FK), `copywriting`, `summary`, `status`, `is_pinned`, `view_count`, `copy_count`, `content_hash` (INDEX), `published_at`, `created_at`, `updated_at` | 中文提示词主表；`copywriting` 仅后台可见，严禁对外暴露；`view_count`/`copy_count` 为冗余计数，按 4.6 定时回写 |
| `article_categories` | `id`, `name` (UNIQUE), `slug` (UNIQUE), `sort_order`, `created_at`, `updated_at` | 文章分类表 |
| `articles` | `id`, `slug` (UNIQUE), `title`, `summary`, `content_md`, `content_html`, `category_id` (FK), `status`, `is_pinned`, `word_count`, `reading_minutes`, `view_count`, `published_at`, `created_at`, `updated_at` | 个人文章表；保存预渲染 HTML 降低每次请求开销（内嵌提示词卡片保留为占位标记，请求时渲染） |
| `friend_links` | `id`, `name`, `url` (UNIQUE), `description`, `group_name`, `sort_order`, `status`, `last_checked_at`, `last_http_status`, `created_at`, `updated_at` | 友情链接表 |
| `api_tokens` | `id`, `name`, `token_hash` (UNIQUE), `scopes`, `last_used_at`, `expires_at`, `revoked_at`, `created_at` | 批量上传接口鉴权令牌表 |
| `slug_redirects` | `id`, `content_type` (`prompt`/`article`), `old_slug`, `target_id`, `created_at`；(`content_type`, `old_slug`) UNIQUE | 修改 slug 后旧地址的 301 跳转表 |
| `import_jobs` | `id`, `token_id` (FK), `total_count`, `created_count`, `updated_count`, `skipped_count`, `failed_count`, `report_json`, `created_at` | 提示词批量导入审计日志表 |
| `admin_users` | `id`, `username` (UNIQUE), `password_hash`, `last_login_at`, `created_at`, `updated_at` | 管理员账户表 |
| `site_settings` | `key` (PK), `value_json`, `updated_at` | 站点设置、About 内容及 SEO/GEO 开关 |
| `prompts_fts` | 虚拟表（`FTS5`, `tokenize='trigram'`）：`title`, `content`, `summary` | 中文提示词全文检索索引（**绝不索引 `copywriting`**） |
| `articles_fts` | 虚拟表（`FTS5`, `tokenize='trigram'`）：`title`, `summary`, `content_md` | 中文文章全文检索索引 |

### 6.2 埋点分析库：`analytics.db`

| 表名 | 核心字段 | 说明 |
| :--- | :--- | :--- |
| `analytics_events` | `id`, `event_type`, `path`, `page_type`, `target_id`, `visitor_hash`, `referrer_domain`, `referrer_url`, `utm_source`, `device_type`, `os_name`, `browser_name`, `meta_json`, `created_at` | 原始埋点流水表（默认保留 60 天） |
| `daily_salts` | `salt_date` (PK), `salt`, `created_at` | 当日匿名访客哈希盐值；只保留当天，跨天删除 |
| `daily_crawler_metrics` | `metric_date`, `crawler_name`, `crawler_type` (`search`/`ai_search`/`ai_training`/`other`), `hits` | 服务端按 UA 统计的爬虫抓取次数（不混入 PV/UV） |
| `daily_site_metrics` | `metric_date` (PK), `pv`, `uv`, `prompt_views`, `prompt_copies`, `article_views`, `outbound_clicks` | 全站日维度指标（永久保留） |
| `daily_content_metrics` | `metric_date`, `content_type`, `target_id`, `pv`, `uv`, `copies`, `avg_duration_sec`, `complete_reads` | 单条提示词/文章日维度效果指标 |
| `daily_referrer_metrics` | `metric_date`, `referrer_domain`, `referrer_type` (`search`/`ai`/`social`/`friend`/`direct`), `pv`, `uv` | 来源域名日维度指标（区分搜索引擎与 AI 引擎引流） |
| `daily_search_metrics` | `metric_date`, `keyword`, `search_count`, `zero_result_count` | 站内搜索词与零结果缺口指标 |

---

## 七、验收标准

每个阶段完成时按下表中属于该阶段的条目逐项验证，全部通过才算完成。

| 类别 | 验收项 | 验证方式 |
| :--- | :--- | :--- |
| **文案隔离** | `copywriting` 不出现在任何公开输出中 | 自动化测试：写入带哨兵字符串的测试提示词，遍历所有公开路由（HTML 页面、`.md` 输出、JSON-LD、`/rss.xml`、`/sitemap.xml`、`/llms.txt`、`/llms-full.txt`、公开 API、搜索结果），任一响应包含哨兵字符串即失败 |
| **中文搜索** | 2 字短词与 3 字以上关键词都能命中 | 测试用例覆盖“人像”“胶片感”“雨夜窗边”等词，结果与预期一致 |
| **批量接口** | 200 条一批在 2 秒内完成，幂等正确 | 同一批数据以 `on_duplicate=skip` 重复提交，第二次 `created = 0`；`dry_run=true` 提交前后数据库条数不变 |
| **埋点** | UV 去重、排除自身访问、隔离爬虫 | 重启服务后同一浏览器当天再次访问，UV 不增加；管理员登录状态下浏览不产生事件；以爬虫 UA 访问只计入 `daily_crawler_metrics` |
| **资源占用** | 长期运行不超内存预算 | 生产环境连续运行 7 天，主进程 RSS 不超过 1.3 节上限，整机可用内存保持在 50% 以上 |
| **性能** | 响应速度与前端体积达标 | 在服务器本机用 `wrk` 以 20 并发压测列表页与详情页，服务端 P95 `< 80ms` 且无 5xx；CSS + JS gzip 后 `< 30KB`；Lighthouse 移动端 Performance ≥ 90、SEO = 100 |
| **备份恢复** | 备份可用 | 取最新备份解压后 `PRAGMA integrity_check` 返回 `ok`，并能在本机用该备份启动站点 |

---

## 八、分阶段开发路线图

### Phase 1：MVP 核心闭环上线
- 初始化工程骨架、SQLite 双库迁移与配置加载。
- 完成简洁美观的前台页面：首页、中文提示词列表与详情页（一键复制 + 类型筛选）、文章列表与阅读页、友链页、关于页。
- 完成 SEO & GEO 基础全套：SSR 语义化标签、Canonical、JSON-LD、`/robots.txt`、`/sitemap.xml`、`/rss.xml`、`/llms.txt` 及 `.md` 纯净输出。
- 完成后台管理：登录鉴权、提示词管理（含 `copywriting` 内部文案管理、后台便捷复制与防泄露隔离）、类型管理、文章与友链管理、API Token 管理。
- 完成 `POST /api/v1/prompts/batch` 批量上传接口、接口文档与 `curl` 调用示例。
- 完成提示词与文章的中文关键词搜索（FTS5 `trigram` + 短词 `LIKE` 回退），支撑列表页搜索框与顶栏搜索入口。
- 完成基础埋点采集（`page_view`、`prompt_copy`、`outbound_click`）、内存队列批量刷盘、内容计数回写与 `daily_salt` 持久化。
- 完成基础数据看板（今日 / 近 7 天的 PV、UV、提示词复制数，以及提示词复制 Top 20），直接查询原始明细表。
- 输出 1C1G 部署配置（systemd + Caddy 自动 HTTPS + 定时备份）。

### Phase 2：深度分析与检索体验增强
- 完善后台分析看板：趋势图、提示词复制转化率榜、按类型聚合效果对比、AI/搜索引擎引流来源分析、零结果搜索词榜。
- 增加 `article_engage` 与 `site_search` 埋点、服务端爬虫抓取统计、每日凌晨聚合任务与过期明细清理。
- 补齐文章内嵌提示词卡片、`/llms-full.txt`。

### Phase 3：运维便利性打磨
- 友链连通性一键检测与状态标记。
- 后台系统资源状态栏（内存、磁盘、DB 体积）与一键下载安全备份。
- 按需微调视觉细节与暗色主题体验。

---

## 九、进入开发前的最后确认项

已确认：后端采用 Go（5.1）；视觉采用暖白纸面 + 暗色模式 + 单一强调色（第三章）；训练型与检索型 AI 爬虫默认允许（4.4）；提示词网址使用 6 位短 ID（4.1）；服务器在境外，无需备案（5.4）；提示词只通过批量接口入库，不提供本地导入工具、不导入历史文件（4.5）。

目前没有待确认项，可以进入 Phase 1 开发。
