```go
go list -json ./assets
```

以 ‌JSON 格式‌列出当前目录下 ./assets 包（或目录）的 Go 模块信息。

命令解析
‌go list‌: Go 工具链中用于列出包的命令。
‌-json‌: 指定输出格式为 JSON，便于程序解析或查看详细的元数据。
‌./assets‌: 目标包路径，指向当前工作目录下的 assets 文件夹（需包含 .go 文件或符合包结构）。