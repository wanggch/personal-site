# 个人网站

项目目前处于需求确认阶段，按「AI 辅助开发流程」推进，约定见 [AGENTS.md](AGENTS.md)。

| 文档 | 说明 |
| --- | --- |
| [PRD](docs/personal-site/PRD.md) | 需求文档，以它为准；后续的技术方案、任务清单、测试用例等也放在 `docs/personal-site/` |
| [Gemini 4 Neon 版需求文档](docs/需求文档-Gemini-4-Neon.md) | 技术草案：目录规划、技术栈、数据库设计，写技术方案时参考 |
| [原始需求](docs/原始需求.md) | 最初的一句话需求 |

## 本机目录规划

依照 `~/wgc/README.md` 与 `~/wgc/06-workspace/README.md` 的目录约定，项目放在 DDCherry Dream 工作区的 `01-code/` 下，运行数据放在同级的 `03-data/` 下。`personal-site` 是工程目录名，公开站名和域名可稍后确定。

本项目是完全独立的新站点，不从其他博客项目迁移文章；当前阶段提示词为纯文本，不上传、不存储配图。

| 用途 | 本机路径 | 使用方式 |
| --- | --- | --- |
| 项目根目录 | `~/wgc/06-workspace/02-ddcherry-dream/01-code/personal-site/` | 存放需求文档和后续源码、测试及部署说明 |
| 需求文档目录 | `~/wgc/06-workspace/02-ddcherry-dream/01-code/personal-site/docs/` | 每个需求一个子目录（`docs/<需求名>/`），PRD 和开发流程各步骤的产出都放在里面 |
| 本地开发数据 | `~/wgc/06-workspace/02-ddcherry-dream/03-data/personal-site/` | 开发时按需创建，存放 `content.db`、`analytics.db` 和 `tmp/`，通过环境变量 `DATA_DIR` 指定 |
| 本地敏感配置 | `~/wgc/06-workspace/02-ddcherry-dream/03-data/personal-site/secrets/personal-site.env` | 存放本地管理员初始凭据、调用线上批量接口所需的地址与 API Token |
| 生产备份归档 | `~/wgc/06-workspace/02-ddcherry-dream/03-data/personal-site/backups/` | 从云服务器同步回本机的 SQLite 压缩备份 |

开发数据、接口密钥、生产备份都应放在源码目录外。本地开发环境和云服务器分别使用独立的数据目录与密钥。
