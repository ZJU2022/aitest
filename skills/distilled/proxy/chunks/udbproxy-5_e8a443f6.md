# 场景: udbproxy综合测试-5月

- 产品: proxy
- UUID: 587248ef-7c80-48e4-a690-6a5b51461906
- 来源: proxy/proxy/data (8).json
- 能力: 从库/HA、数据库代理、资源回收、参数模板、实例创建链路

## API 流程

AddUDBProxyReplicaDB → CreateUDBInstance → CreateUDBProxy → CreateUDBSlave → CreateUHostInstance → DeleteUDBInstance → DeleteUDBProxy → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUDBProxy → DescribeUHostInstance → DescribeVPC → ListAlertStrategy → ListUDBParamTemplate → ListUDBProxyInstanceByDB → ModifyUDBProxyParam → ModifyUDBProxyReadWeight → StopUDBInstance

## SQL: 登录mysql查看链接分布

- show processlist;
