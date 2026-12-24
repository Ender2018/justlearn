# JustLearn · 交互式 AI 学习笔记站

把长篇技术文章与教程转化为**清晰简洁、可交互、模块化**的学习卡片（30 秒速览 + Mermaid 流程图 + 折叠概念卡 + 随堂自测）。

- 需求文档：[docs/PRD.md](./docs/PRD.md)
- 技术方案：[docs/TECH_DESIGN.md](./docs/TECH_DESIGN.md)

## 本地预览

1. 构建前端并启动 Go + Gin 本地预览服务（访问 `http://localhost:8080`）：
   ```bash
   npm --prefix web run build
   go run ./cmd/server
   ```
2. 或开发态热更新预览（访问 `http://localhost:5173`）：
   ```bash
   npm --prefix web run dev
   ```
3. 校验所有笔记 JSON Schema / 重建目录索引：
   ```bash
   go run ./cmd/server -validate
   go run ./cmd/server -rebuild-index
   ```

## 静态托管（GitHub Pages / Cloudflare Pages）

执行 `npm --prefix web run build` 后，`web/dist/` 目录会自动包含 `data/` 下的全部静态笔记数据，可直接作为纯静态站点发布。
