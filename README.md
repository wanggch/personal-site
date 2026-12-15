# 个人网站

项目目前处于需求规划阶段。请其他 AI 独立撰写需求文档时，只需提供 [原始需求](docs/原始需求.md)。当前采用的方案是 [Gemini 4 Neon 版需求文档](docs/需求文档-Gemini-4-Neon.md)。

## 本机目录规划

依照 `~/wgc/README.md` 与 `~/wgc/06-workspace/README.md` 的目录约定，项目放在 DDCherry Dream 工作区的 `01-code/` 下，运行数据放在同级的 `03-data/` 下。`personal-site` 是工程目录名，公开站名和域名可稍后确定。

本项目是完全独立的新站点，不从其他博客项目迁移文章；当前阶段提示词为纯文本，不上传、不存储配图。

| 用途 | 本机路径 | 使用方式 |
| --- | --- | --- |
| 项目根目录 | `~/wgc/06-workspace/02-ddcherry-dream/01-code/personal-site/` | 存放需求文档和后续源码、测试及部署说明 |
| 需求文档目录 | `~/wgc/06-workspace/02-ddcherry-dream/01-code/personal-site/docs/` | 保留 `原始需求.md`，各版方案按 `需求文档-模型名.md` 命名 |
| 本地开发数据 | `~/wgc/06-workspace/02-ddcherry-dream/03-data/personal-site/` | 开发时按需创建，存放 `content.db`、`analytics.db` 和 `tmp/`，通过环境变量 `DATA_DIR` 指定 |
| 本地敏感配置 | `~/wgc/06-workspace/02-ddcherry-dream/03-data/personal-site/secrets/personal-site.env` | 存放本地管理员初始凭据、调用线上批量接口所需的地址与 API Token |
| 生产备份归档 | `~/wgc/06-workspace/02-ddcherry-dream/03-data/personal-site/backups/` | 从云服务器同步回本机的 SQLite 压缩备份 |

开发数据、接口密钥、生产备份都应放在源码目录外。本地开发环境和云服务器分别使用独立的数据目录与密钥。
