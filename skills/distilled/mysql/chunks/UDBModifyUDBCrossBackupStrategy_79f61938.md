# HTTP: UDB|ModifyUDBCrossBackupStrategy

产品: mysql | 场景: 跨地域备份巡检 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "ModifyUDBCrossBackupStrategy",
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
      "Expected": "ModifyUDBCrossBackupStrategyResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "10"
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
  "Name": "开启跨地域备份",
  "Parameters": {},
  "Payload": {
    "Action": "ModifyUDBCrossBackupStrategy",
    "BackupEnabled": 1,
    "DBId": "${DBId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SaveDays": 7,
    "TargetRegionCode": "cn-sh2",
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
