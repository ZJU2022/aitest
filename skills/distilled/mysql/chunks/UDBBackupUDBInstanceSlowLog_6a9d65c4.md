# HTTP: UDB|BackupUDBInstanceSlowLog

产品: mysql | 场景: 日志场景覆盖03-拨测 (mysql/mysql/data (15).json)

```json
{
  "ApiName": "BackupUDBInstanceSlowLog",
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
      "Expected": "BackupUDBInstanceSlowLogResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "13"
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
  "Name": "打包慢日志",
  "Parameters": {},
  "Payload": {
    "Action": "BackupUDBInstanceSlowLog",
    "BackupName": "Autotest-Slowlog",
    "BeginTime": "${GetTimestamp()}",
    "DBId": "${DBId}",
    "EndTime": "${GetTimestamp()}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
