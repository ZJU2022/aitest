# HTTP: UDB|UpdateUDBInstanceBackupStrategy

产品: sqlserver | 场景: SQLServer综合测试-新 (sqlserver/sqlserver/data (9).json)

```json
{
  "ApiName": "UpdateUDBInstanceBackupStrategy",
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
      "Expected": "UpdateUDBInstanceBackupStrategyResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "25"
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
  "Name": "修改自动备份策略",
  "Parameters": {},
  "Payload": {
    "Action": "UpdateUDBInstanceBackupStrategy",
    "BackupDate": "0011111",
    "BackupMethod": "logic",
    "BackupTime": 3,
    "DBId": "${DBId}",
    "ForceDump": false,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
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
