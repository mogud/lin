# Lin for VS Code

VS Code 语言支持插件（零外部 npm 依赖），提供：

- `.lin` 语法高亮（关键字、注解 `@Test`/`@Bench`/`@Serialize`、内建类型、数字/字符串/转义、嵌套块注释）
- 括号匹配、自动闭合、注释快捷键与缩进规则
- 内置 `lin lsp` 客户端：实时语法/类型诊断波浪线、悬停签名提示（Hover）、跨文件跳转定义（Go to Definition）与文档格式化（Format Document / Format on Save）
- 命令面板快捷运行全仓测试（`Lin: Run Workspace Tests`）

## 本地启用方式

### 方式一：使用 `just` 一键本地安装（推荐）

在仓库根目录执行（会自动构建 `.lin/bin/lin(.exe)` 并以 Junction/软链安装到扩展目录）：

```bash
just install-vscode
```

如需安装到其他基于 VS Code 的编辑器扩展目录，可传入自定义路径：

```powershell
just install-vscode "$env:USERPROFILE\.cursor\extensions"
```

卸载链接：

```bash
just uninstall-vscode
```

重启或重载编辑器窗口（`Developer: Reload Window`）即可生效。

### 方式二：扩展开发宿主调试

在 VS Code 中打开 `editors/vscode` 目录，按 `F5` 启动 Extension Development Host。

## 配置项

- `lin.executablePath`：自定义 `lin` 可执行文件路径；留空时自动优先查找工作区 `.lin/bin/lin(.exe)`，其次回退到 `PATH` 中的 `lin`。
- `lin.format.enable`：是否启用文档格式化（默认 `true`）。
- `lin.lsp.enable`：是否启用内置 `lin lsp` 语言服务（默认 `true`）。
