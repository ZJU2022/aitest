# 场景: 自动回收-mysql、udbproxy

- 产品: mysql
- UUID: 4e61f2bc-f98f-490c-9872-f9517621b7e3
- 来源: mysql/mysql/data.json
- 能力: 从库/HA、数据库代理、资源回收

## API 流程

DeleteUDBInstance → DeleteUDBProxy → DescribeUDBInstance → DescribeUDBInstanceState → ListUDBProxyInstanceByDB → StopUDBInstance → StopUDBProxy

