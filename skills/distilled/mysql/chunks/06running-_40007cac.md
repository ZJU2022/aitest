# 场景: 容灾06非running状态不触发自动容灾-

- 产品: mysql
- UUID: 3d7b7bc1-7bc7-4d88-8add-78a606472449
- 来源: mysql/mysql/data (11).json
- 能力: 资源回收、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → GetMetric → IDescribeUDBInstance → ListUDBParamTemplate → PoweroffUHostInstance → StartUHostInstance → StopUDBInstance → StopUHostInstance → TerminateUHostInstance

