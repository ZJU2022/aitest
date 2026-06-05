# HTTP: UDB|CreateUDBInstance

产品: sqlserver | 场景: SQLServer综合测试-Quatity (sqlserver/sqlserver/data (9).json)

```json
{
  "ApiName": "CreateUDBInstance",
  "ApiPrefix": "/",
  "Assertion": [
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": 0,
      "Expression": "RetCode",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "CreateUDBInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "2"
  ],
  "Domain": "${Url}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建单点DB(2核4G)",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUDBInstance",
    "AdminPassword": "${AdminPassword}",
    "AdminUser": "${AdminUser}",
    "AlarmTemplateId": "",
    "BackupCount": 0,
    "BackupDuration": 0,
    "BackupId": 0,
    "BackupTime": 0,
    "BackupURL": "",
    "BackupZone": "",
    "CPU": 2,
    "CaseSensitivityParam": 0,
    "ChargeType": "${ChargeType}",
    "ClusterRole": "",
    "CouponId": "",
    "DBSubVersion": "",
    "DBTypeId": "${DBTypeId}",
    "DisableSemisync": false,
    "DiskSpace": "${DiskSpace}",
    "EnableIPv6": false,
    "InstanceMode": "${InstanceMode}",
    "InstanceType": "${InstanceType}",
    "MachineType": "",
    "MemoryLimit": 4000,
    "Name": "autotest-SQLServer",
    "Port": 1433,
    "ProjectId": "${ProjectId}",
    "Quantity": 0.01,
    "Region": "${Region}",
    "SSDType": "",
    "SpecificationClass": "",
    "SpecificationType": "",
    "StorageClass": "",
    "SubnetId": "${SubnetId}",
    "Tag": "",
    "VPCId": "${VPCId}",
    "Zone": "${Zone}",
    "couponType": "udb"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
