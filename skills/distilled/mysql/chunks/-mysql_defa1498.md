# 场景: 自动回收-mysql

- 产品: mysql
- UUID: 56d2cddb-9d3a-4f3f-9594-1034bdcc8d56
- 来源: mysql/mysql/data.json
- 能力: 从库/HA、资源回收

## API 流程

DeleteUDBInstance → DescribeUDBInstance → DescribeUDBInstanceState → StopUDBInstance

