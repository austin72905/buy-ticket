# Project Rules

## Encoding

- Read `doc/encoding.md` before editing text files in this repository.
- Keep source files, docs, JSON, YAML, SQL, and generated docs as UTF-8.
- Prefer `apply_patch` for manual edits.
- Do not rewrite text files with PowerShell `Set-Content` or `Out-File`.
- Do not pipe `Get-Content` back into `Set-Content` or `Out-File`.
- If a script must write text files, write UTF-8 without BOM explicitly.
- Be extra careful with `docs/docs.go`, `docs/swagger.json`, and `docs/swagger.yaml` because they are generated and may contain non-ASCII text.

## 程式註解

- 不得擅自刪除使用者新增的註解。重構或搬移程式碼時，應一併保留相關註解。
- 新增或修改的程式註解與文件註解，說明文字一律使用繁體中文。
- Go 匯出宣告的文件註解以原本的識別名稱開頭，後續用繁體中文說明。
- 保留 `//go:embed`、`@Param` 等工具指令與標記的既有語法。
