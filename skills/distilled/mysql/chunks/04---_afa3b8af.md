# 场景: 创建升降级04-存转存-海外云盘-拨测

- 产品: mysql
- UUID: cb57f8de-bd21-4c11-aea4-0aca0003f0d9
- 来源: mysql/mysql/data (19).json
- 能力: 升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → GetResourceRenewPrice → ListUDBParamTemplate → PoweroffUHostInstance → ResizeUDBInstance → StopUDBInstance → TerminateUHostInstance

