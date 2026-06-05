# 场景: udbproxy综合测试-接入Nuwa

- 产品: mysql
- UUID: 89606b1d-6519-43a8-ac2f-fd8ef5b35a2a
- 来源: mysql/mysql/data (8).json
- 能力: 从库/HA、数据库代理、资源回收、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUDBProxy → CreateUHostInstance → DeleteUDBInstance → DeleteUDBProxy → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListAlertStrategy → ListUDBParamTemplate → ListUDBProxyInstanceByDB → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance

