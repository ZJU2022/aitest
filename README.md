# UDB AI测试助手（命令行仍叫 `dbassist`）

面向 **UCloud UDB**（MySQL / PostgreSQL / SQL Server / MongoDB / Proxy）的 **Nuwa 拨测场景**制作助手。

帮你：准备 Cursor 任务 → **自动检查 JSON** → 看覆盖矩阵。  
**写场景 JSON 请在 Cursor 里 @db-automation**。

## 三步上手

### ① 写需求

```bash
./dbassist run requirements/你的需求.md
```

或网页 `./dbassist serve` → **① 写需求**

### ② Cursor 写 JSON

@db-automation，粘贴任务话术。Agent 写好 `output/<产品>/xxx.json`。

### ③ 自动检查 → 导入 Nuwa

网页在检测到 JSON 后**自动 finish 校验**。通过后 Nuwa 导入（覆盖导入勾选「覆盖变量组」）。

```bash
./dbassist finish output/mysql/xxx.json   # 命令行等价
```

---

## 网页菜单

| 菜单 | 功能 |
|------|------|
| 怎么用 | 三步说明 |
| ① 写需求 | 生成 Cursor 任务 + **自动检查 JSON** |
| ② 检查 JSON | 手动复查任意文件 |
| ③ 覆盖矩阵 | UDB 场景覆盖表 |
| ④ 发版回归 | Cursor 回归任务单 |
| 技术原理 | 蒸馏 / RAG / Skill / finish 说明 |

---

## 命令行

| 命令 | 干什么 |
|------|--------|
| `./dbassist run requirements/xx.md` | 生成 Cursor 任务 |
| `./dbassist finish output/.../xx.json` | 检查 JSON |
| `./dbassist serve` | 打开 UDB AI测试助手 |

---

## 目录

```text
data/mysql/    UDB 已有自动化语料
requirements/  测试需求
output/        任务单 + Agent 生成的 json
config/        工程约束（密码、变量组模板）
```
