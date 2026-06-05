# 场景: 单点实例计费验证

- 产品: mysql
- UUID: 5373e5b6-4c26-4cbf-b657-9cdb20ad2389
- 来源: mysql/mysql/data (17).json
- 能力: 资源回收、计费项、参数模板、实例创建链路

## API 流程

CreateUDBInstance → DeleteUDBInstance → DescribeUDBInstancePrice → DescribeUDBInstanceState → GetOrderDetailInfo → ListUDBParamTemplate → StopUDBInstance

