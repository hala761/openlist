# OpenList 4.1.10 中文输入修复版

后端同步至 [OpenList 主分支 4df9d8d](https://github.com/OpenListTeam/OpenList/commit/4df9d8dbb9023b534bb9a8763a6da35a6e0e03a9)，保留本项目的索引构建、取消与中文匹配逻辑。版本号中的 4.1.10 标记前端兼容基线。frontend/ 保存 v4.1.10 源码，public/dist/ 包含该版本的兼容资源、下载修复及旧浏览器目录脚本换行修正。server/static/static.go 将 ime.js 嵌入页面，避免选词过程中反复写入拼音。已内置脚本，无需重复添加 OpenList-IME-head.txt。

## 升级与兼容性

文件详情与列表下载使用带签名的站内下载地址，不依赖新窗口。浏览器仍可能要求允许多个文件自动下载。只选文件夹时将进入打包下载流程，打包下载依赖浏览器的流式下载支持。子路径及请求失败处理同步自[官方前端 #562](https://github.com/OpenListTeam/OpenList-Frontend/pull/562)。

全新安装沿用旧版控制台初始化，首次运行自动生成随机管理员密码，也可提前设置 OPENLIST_ADMIN_PASSWORD。

升级前先停服，完整备份原程序、配置和 data 目录，外置数据库需另行备份。新版后端会迁移表结构，SQLite 使用 WAL。回退时请恢复同一份备份。首次升级后刷新浏览器缓存，如使用自定义前端或 CDN，请检查是否仍在加载旧资源。

本次合并包含驱动、网络、数据库、权限过滤、媒体库等后端更新。媒体库及 MCP 默认关闭。旧界面不包含新版媒体库等专用页面，也没有整体引入新版前端的依赖更新。选择兼容模式时请评估旧前端依赖的安全风险。自动测试会在 Chromium 中分别验证现代入口及强制加载旧版入口的登录、目录浏览及禁用弹窗时的文件下载，无法代替特定旧设备的实测。

## 本地编译

使用 Go 1.27.4、GCC 和现有的 public/dist/ 资源。在 Linux AMD64 上执行

```sh
conf=github.com/OpenListTeam/OpenList/v4/internal/conf
CGO_ENABLED=1 go build -trimpath -tags=jsoniter,sqlite_cgo_compat -ldflags="-s -w -X $conf.Version=v4.1.10-IME -X $conf.WebVersion=v4.1.10" -o openlist .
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
