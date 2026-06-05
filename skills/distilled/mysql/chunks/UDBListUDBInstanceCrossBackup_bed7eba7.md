# HTTP: UDB|ListUDBInstanceCrossBackup

产品: mysql | 场景: 跨地域备份巡检 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "ListUDBInstanceCrossBackup",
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
      "AssertionType": 2,
      "Expected": "Success",
      "Expression": "\"DataSet\"\\s*:\\s*\\[\\s*{[^}]*\"State\"\\s*:\\s*\"([^\"]+)\"",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "ListUDBCrossBackupResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 10,
  "Dependency": [
    "16"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DataSet.0.BackupId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "BackupId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 300,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确认自动备份成功，获取跨地域备份ID",
  "Parameters": {},
  "Payload": {
    "Action": "ListUDBInstanceCrossBackup",
    "DBId": "${DBId}",
    "Limit": 5000,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 60,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
