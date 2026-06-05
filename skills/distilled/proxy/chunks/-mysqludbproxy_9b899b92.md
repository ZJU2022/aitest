# 场景: 自动回收-mysql、udbproxy

- 产品: proxy
- UUID: 35c43fd8-0c8f-4ad9-82a7-f48310a10516
- 来源: proxy/proxy/data (8).json
- 能力: 从库/HA、数据库代理、资源回收

## API 流程

DeleteUDBInstance → DeleteUDBProxy → DescribeUDBInstance → DescribeUDBInstanceState → ListUDBProxyInstanceByDB → StopUDBInstance → StopUDBProxy

