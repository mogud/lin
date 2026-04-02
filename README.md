# lin

## 本地治理检查（语法/语义变更）

- 任何语法或语义特性变更，都需要同步更新 `docs/superpowers/feature-matrix.yaml`。
- 提交前先在本地执行：
  - `go test ./...`
  - `bash scripts/feature-sync --strict --matrix docs/superpowers/feature-matrix.yaml`
  - `bash scripts/docs-lint`
  - 或一键执行：`bash scripts/pre-merge-check`
