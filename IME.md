# OpenList 4.1.10 中文输入修复版

后端来自 OpenList v4.1.10，frontend/ 保存 OpenListTeam/OpenList-Frontend 同版本源码。public/dist/ 包含官方同版本标准前端资源。server/static/static.go 将 ime.js 嵌入页面，避免选词过程中反复写入拼音。已内置脚本，无需重复添加 OpenList-IME-head.txt。

## 本地编译

使用 Go 1.25.0、GCC 和现有的 public/dist/ 资源。在 Linux AMD64 上执行

```sh
conf=github.com/OpenListTeam/OpenList/v4/internal/conf
CGO_ENABLED=1 go build -trimpath -tags=jsoniter -ldflags="-s -w -X $conf.Version=v4.1.10-IME -X $conf.WebVersion=v4.1.10" -o openlist .
./openlist server
```

安装 Playwright 和 Chromium 后可执行 `node server/static/ime.test.cjs`。模拟事件测试通过，仍需用 iPhone 真机复测搜索与重命名。

原后端工作流保存在 .github/upstream-workflows/，避免触发上游发布任务。前端与后端分别保留原许可证。

## 许可证

后端保留根目录 LICENSE 中的 AGPL v3，前端保留 frontend/LICENSE 中的 MIT 许可。docs/initial-apache-license.txt 仅归档建仓时的 Apache 2.0 模板，不改变上游代码的授权。

## 搜索索引修复

升级后，在管理后台的索引设置中选定引擎并保存，再执行一次完整重建。Bleve 旧索引不含新的文件名和路径映射，必须重建。重建会清空当前引擎的旧索引，停止后请重新构建。

- SQLite 下的 database 和 database_non_full_text 都使用数据库匹配。Bleve 在本机运行，支持中文文件名片段、空格分隔的多个条件，以及目录和文件类型过滤。
- Meilisearch 需要单独运行服务。请检查 data/config.json 中 meilisearch 的 host、api_key 和 index。容器内的 localhost 指向容器自身。使用专用索引，避免重建时影响其他应用。此版本尊重服务端的分页上限。
- 索引时每批最多写入 1000 条。单次目录读取向驱动传递两分钟超时，实际中止取决于驱动对上下文取消的支持。个别目录无法读取时，任务继续扫描其他目录，进度中显示首个错误。

## 自动发布

每次推送到 main，GitHub Actions 对该次推送的最新提交运行搜索与中文输入回归测试，编译 Linux AMD64 版本并验证压缩包。测试或打包失败时不会发布。成功后在 [Releases](https://github.com/hala761/openlist/releases) 生成独立版本，编号使用工作流运行序号。前端源码保持初始版本时嵌入 public/dist，源码变化后从 frontend 重新构建并使用 v4.1.10 语言包。
