# HTTP: UDB|BackupUDBInstance

产品: mysql | 场景: （备份）基础回归验证03-拨测 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "BackupUDBInstance",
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
      "Expected": "BackupUDBInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "20"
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
  "Name": "逻辑备份",
  "Parameters": {},
  "Payload": {
    "Action": "BackupUDBInstance",
    "BackupMethod": "",
    "BackupName": "逻辑备份测试",
    "Blacklist": "",
    "DBId": "${DBId}",
    "ForceBackup": false,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "UseBlacklist": false,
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
