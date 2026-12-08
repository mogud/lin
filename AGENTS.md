# Lin 工程协作约定

## 项目定位与红线

Lin 是一门**编译快、心智简洁、易于自举的应用级语言**。详细规范见 [docs/spec.md](docs/spec.md)，阶段目标见 [docs/roadmap.md](docs/roadmap.md)，编译器架构见 [docs/architecture.md](docs/architecture.md)。

`archive/` 目录保存旧原型作为只读参考库，不参与新版构建、测试与文档门禁，禁止修改 `archive/` 中的历史文件。

### 硬红线（禁止引入核心编译器）

- 禁止将泛型做成通用 CTFE indexer；禁止引入 `Type` 一等值、HKT、DT 或全功能 CTFE 解释器。
- 禁止引入 `class` 类继承与 `in`/`out` 协变逆变（泛型默认 100% Invariant）。
- 禁止引入 `own`/`co`/`share`/`weak` 多轨所有权、`from` 借用来源证明、静态/动态独占访问保护、原址部分析构、手动 Allocator Lease 或 RAII `Drop`。
- 在 M5 完成自举前，只维护单一主力后端（C17 + 自研极简 Mark-Sweep GC Runtime），不同时维护多后端或多套内部 schema 版本。

## 日常命令

统一使用根目录 [justfile](justfile) 作为开发入口（仅需 C17 编译器，零 Go 依赖）：

```bash
just check        # 全套原生 Lin 测试 + C17 种子自举不动点校验（日常唯一必跑门禁）
just build        # 从 bootstrap/lin.c 种子构建 .lin/bin/lin.exe
just test         # 运行 compiler、std/* 与 tests 原生测试
just bootstrap    # 校验 stage1.c == stage2.c 字节不动点
just update-seed  # 仅在编译器自身使用新语法或里程碑时刷新 bootstrap/lin.c
```

## 文档纪律

- 仓库只维护 3 份精简活文档：`docs/spec.md`、`docs/roadmap.md`、`docs/architecture.md`。
- `docs/roadmap.md` 只勾选 `[x]` / `[ ]` 与更新极简断点，**严禁按提交追加流水账、过程日记、命令输出或测试耗时**；过程细节由 Git 提交历史承担。
- 优先编写端到端 `.lin` 编译运行测试与精准诊断测试，避免脆弱的内部 IR 快照膨胀。

## 编码与提交规范

- 所有文本文件统一使用 **UTF-8（无 BOM）** 与 **LF（`\n`）** 换行，禁止 CRLF。
- Git 提交使用 Conventional Commits 1.0.0 格式，描述使用中文，技术名称与标识符保留原文：

```text
<type>[可选 scope][可选 !]: <中文描述>
```

常用 type：`feat`、`fix`、`docs`、`refactor`、`test`、`build`、`perf`、`chore`。
