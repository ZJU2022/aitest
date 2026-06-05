# 场景: 自动回收-mysql、udbproxy-copy

- 产品: mysql
- UUID: 899b0589-ddd5-45dd-9bad-3b4132d8e05a
- 来源: mysql/mysql/data.json
- 能力: 从库/HA、数据库代理、资源回收

## API 流程

DeleteUDBInstance → DeleteUDBProxy → DescribeUDBInstance → DescribeUDBInstanceState → ListUDBProxyInstanceByDB → StopUDBInstance → StopUDBProxy

