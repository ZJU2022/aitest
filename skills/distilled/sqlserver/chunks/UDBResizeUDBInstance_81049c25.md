# HTTP: UDB|ResizeUDBInstance

产品: sqlserver | 场景: SQLServer综合测试-新 (sqlserver/sqlserver/data (9).json)

```json
{
  "ApiName": "ResizeUDBInstance",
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
      "Expected": "ResizeUDBInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "14"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "实例升级（8核16G）",
  "Parameters": {},
  "Payload": {
    "Action": "ResizeUDBInstance",
    "CPU": 8,
    "ChargeType": "${ChargeType}",
    "CouponId": "",
    "DBId": "${DBId}",
    "DiskSpace": "${DiskSpace}",
    "InstanceMode": "${InstanceMode}",
    "InstanceType": "${InstanceType}",
    "MachineType": "",
    "MemoryLimit": 16000,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SSDType": "",
    "SpecificationType": "",
    "StartAfterUpgrade": false,
    "UDBCId": "",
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
