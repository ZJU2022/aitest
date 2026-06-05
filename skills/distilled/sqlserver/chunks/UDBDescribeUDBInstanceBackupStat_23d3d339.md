# HTTP: UDB|DescribeUDBInstanceBackupState

产品: sqlserver | 场景: SQLServer综合测试-新 (sqlserver/sqlserver/data (9).json)

```json
{
  "ApiName": "DescribeUDBInstanceBackupState",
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
      "Expression": "State",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "DescribeUDBInstanceBackupStateResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "29"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 15,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确认备份成功",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUDBInstanceBackupState",
    "BackupId": "${BackupId}",
    "BackupZone": "",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 10,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
