# 场景: 自动回收-sqlserver

- 产品: sqlserver
- UUID: ebaba769-dfe0-471d-9a1a-45372bd55626
- 来源: sqlserver/sqlserver/data (9).json
- 能力: 资源回收

## API 流程

DeleteUDBInstance → DescribeUDBInstance → DescribeUDBInstanceState → StopUDBInstance

