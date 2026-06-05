# HTTP: UDB|BackupUDBInstanceBinlog

产品: mysql | 场景: 日志场景覆盖03-拨测 (mysql/mysql/data (15).json)

```json
{
  "ApiName": "BackupUDBInstanceBinlog",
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
      "Expected": "BackupUDBInstanceBinlogResponse",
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
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "打包Binlog",
  "Parameters": {},
  "Payload": {
    "Action": "BackupUDBInstanceBinlog",
    "BackupFile": "${BackupFile}",
    "BackupName": "Autotest-Binlog",
    "DBId": "${DBId}",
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
