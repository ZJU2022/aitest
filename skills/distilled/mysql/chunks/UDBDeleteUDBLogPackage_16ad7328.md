# HTTP: UDB|DeleteUDBLogPackage

产品: mysql | 场景: 日志场景覆盖03-拨测 (mysql/mysql/data (15).json)

```json
{
  "ApiName": "DeleteUDBLogPackage",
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
      "Expected": "DeleteUDBLogPackageResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "15"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 20,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "删除慢查询日志",
  "Parameters": {},
  "Payload": {
    "Action": "DeleteUDBLogPackage",
    "BackupId": "${SlowlogBackupId}",
    "BackupZone": "${BackupZone}",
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
