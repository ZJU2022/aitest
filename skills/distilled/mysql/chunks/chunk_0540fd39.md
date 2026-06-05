# 场景: 从库实例计费验证

- 产品: mysql
- UUID: 2d490baa-81dd-4727-87be-6607c65a45fc
- 来源: mysql/mysql/data (17).json
- 能力: 从库/HA、资源回收、计费项、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUDBSlave → DeleteUDBInstance → DescribeUDBInstancePrice → DescribeUDBInstanceState → GetResourceRenewPrice → ListUDBParamTemplate → StopUDBInstance

