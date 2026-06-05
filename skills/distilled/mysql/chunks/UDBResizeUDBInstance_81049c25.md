# HTTP: UDB|ResizeUDBInstance

产品: mysql | 场景: （单点升高可用）基础回归验证05-拨测 (mysql/mysql/data (17).json)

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
  "DelayTime": 2,
  "Dependency": [
    "10"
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
  "Name": "规格升级，磁盘升级",
  "Parameters": {},
  "Payload": {
    "Action": "ResizeUDBInstance",
    "CPU": "",
    "CouponId": "",
    "DBId": "${DBId}",
    "DiskSpace": "${ResizeDiskspace}",
    "InstanceMode": "Normal",
    "InstanceType": "${InstanceType}",
    "MachineType": "${ResizeMachineType}",
    "MemoryLimit": "",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SSDType": "",
    "SpecificationType": "${ResizeSpecificationType}",
    "StartAfterUpgrade": false,
    "UDBCId": "",
    "Zone": "${Zone}"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
