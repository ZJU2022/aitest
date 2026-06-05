# 场景: 高可用实例计费验证

- 产品: mysql
- UUID: 6d2279f2-6e6d-46d5-93c3-cebb85db30d8
- 来源: mysql/mysql/data (17).json
- 能力: 从库/HA、资源回收、计费项、参数模板、实例创建链路

## API 流程

CreateUDBInstance → DeleteUDBInstance → DescribeUDBInstancePrice → DescribeUDBInstanceState → GetOrderDetailInfo → ListUDBParamTemplate → StopUDBInstance

