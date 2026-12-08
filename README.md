# Lin

Lin 是一门追求**秒级编译、简洁类型系统、现代开发体验与开箱即用交叉编译**的应用级编程语言。
编译器已完成纯 Lin 自举，当前仅需任意 C17 编译器（`gcc`/`clang`）即可从 `bootstrap/lin.c` 种子完成构建，未来计划通过原生后端实现无需外部 C 工具链的跨平台交叉编译。

- 语言核心规范与边界：[docs/spec.md](docs/spec.md)
- 迭代里程碑：[docs/roadmap.md](docs/roadmap.md)
- 编译器架构：[docs/architecture.md](docs/architecture.md)
- 协作与提交约定：[AGENTS.md](AGENTS.md)

## 快速开始

使用 `just` 运行日常任务：

```bash
just check        # 全套原生测试 + C17 种子自举不动点校验
just build        # 构建 .lin/bin/lin.exe
just test         # 运行 compiler / std/* / tests 原生测试
just bench        # 运行 compiler 与 std/json 基准测试
just bootstrap    # 验证 stage1.c == stage2.c 字节级不动点
```
