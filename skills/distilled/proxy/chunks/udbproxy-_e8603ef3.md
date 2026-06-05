# 场景: udbproxy综合测试-告警策略自动化

- 产品: proxy
- UUID: e709fe6b-bce0-4260-8b1a-a91cdd5dab8d
- 来源: proxy/proxy/data (8).json
- 能力: 从库/HA、数据库代理、资源回收、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUDBProxy → CreateUHostInstance → DeleteUDBInstance → DeleteUDBProxy → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListAlertStrategy → ListUDBParamTemplate → ListUDBProxyInstanceByDB → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance

