# HTTP: UPgSQL|UpdateUPgSQLBackupStrategy

产品: pgsql | 场景: PG综合测试-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "UpdateUPgSQLBackupStrategy",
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
      "Expected": "UpdateUPgSQLBackupStrategyResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "34"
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
    "Action": "UpdateUPgSQLBackupStrategy",
    "BackupMethod": "",
    "BackupTimeRange": "01:00~02:00",
    "BackupWeek": "1,2,3,4,7",
    "InstanceID": "${InstanceID}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UPgSQL",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
