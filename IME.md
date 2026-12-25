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
