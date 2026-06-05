# 场景: 自动回收-pg

- 产品: pgsql
- UUID: e3d951aa-718b-4975-9fe0-425dcccbd75f
- 来源: pgsql/pgsql/data (6).json
- 能力: 从库/HA、资源回收

## API 流程

DeleteUPgSQLInstance → GetUPgSQLInstance → ListUPgSQLInstance → StopUPgSQLInstance

