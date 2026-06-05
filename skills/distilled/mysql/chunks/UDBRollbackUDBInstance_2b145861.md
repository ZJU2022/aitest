# HTTP: UDB|RollbackUDBInstance

产品: mysql | 场景: 备份回档场景覆盖-回档至原实例-物理备份-拨测 (mysql/mysql/data (16).json)

```json
{
  "ApiName": "RollbackUDBInstance",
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
      "Expected": "RollbackUDBInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "22"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 30,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "回档至原实例",
  "Parameters": {},
  "Payload": {
    "Action": "RollbackUDBInstance",
    "ProjectId": "${ProjectId}",
    "RecoveryTime": "${BackupTime}",
    "Region": "${Region}",
    "SrcDBId": "${DBId}",
    "Tables": "test.users"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 10,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
