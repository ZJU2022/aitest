# HTTP: UPgSQL|ListUPgSQLBackup

产品: pgsql | 场景: PG综合测试-api-01-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "ListUPgSQLBackup",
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
      "Expected": "Success",
      "Expression": "DataSet.0.State",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "ListUPgSQLBackupResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "12"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DataSet.0.BackupID",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "BackupID"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 10,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确认备份成功且拿到备份Id",
  "Parameters": {},
  "Payload": {
    "Action": "ListUPgSQLBackup",
    "BackupType": 0,
    "InstanceID": "${InstanceID}",
    "Limit": 1000,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UPgSQL",
  "Recycle": false,
  "RetryTime": 20,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
