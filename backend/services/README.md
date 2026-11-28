# Wails3 前端接口层

`main.go` 只注册本目录中的服务。前端通过生成的
`frontend/bindings/dex/backend/services/` 调用接口。

- 此目录只负责接口适配和转发，不重复实现业务逻辑。
- 模组检查、下载、模板等逻辑继续位于各自业务包。
- 使用私有字段组合业务对象，显式列出允许前端调用的方法，避免嵌入对象时意外暴露内部方法。
- 配置磁盘加载等启动操作由 Go 内部调用，不暴露给前端。

修改接口后，在项目根目录运行：

```sh
wails3 generate bindings -ts -clean=false
```
