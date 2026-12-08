# Lin for VS Code

VS Code 语言支持插件（零外部 npm 依赖），提供：

- `.lin` 语法高亮（关键字、注解 `@Test`/`@Bench`/`@Serialize`、内建类型、数字/字符串/转义、嵌套块注释）
- 括号匹配、自动闭合、注释快捷键与缩进规则
- 基于 `lin fmt` 的文档格式化（支持未保存缓冲区与 Format on Save）
- 命令面板快捷运行全仓测试（`Lin: Run Workspace Tests`）

## 本地启用方式

### 方式一：符号链接到 VS Code 扩展目录（开发推荐）

Windows (PowerShell)：

```powershell
New-Item -ItemType Junction -Path "$env:USERPROFILE\.vscode\extensions\lin-lang" -Target "D:\Projects\lin\editors\vscode"
```

macOS / Linux：

```bash
ln -s /path/to/lin/editors/vscode ~/.vscode/extensions/lin-lang
```

重启或重载 VS Code 窗口（`Developer: Reload Window`）即可生效。

### 方式二：扩展开发宿主调试

在 VS Code 中打开 `editors/vscode` 目录，按 `F5` 启动 Extension Development Host。

## 配置项

- `lin.executablePath`：自定义 `lin` 可执行文件路径；留空时自动优先查找工作区 `.lin/bin/lin(.exe)`，其次回退到 `PATH` 中的 `lin`。
- `lin.format.enable`：是否启用 `lin fmt` 格式化（默认 `true`）。
