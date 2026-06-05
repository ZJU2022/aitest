# HTTP: UDB|ModifyUDBBinlogBackupStrategy

产品: mysql | 场景: binlog转储01-回档至原实例-拨测 (mysql/mysql/data (14).json)

```json
{
  "ApiName": "ModifyUDBBinlogBackupStrategy",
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
      "Expected": "ModifyUDBBinlogBackupStrategyResponse",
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
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "开启远端Binlog",
  "Parameters": {},
  "Payload": {
    "Action": "ModifyUDBBinlogBackupStrategy",
    "BinlogRemoteSaveDays": 7,
    "DBId": "${DBId}",
    "EnableBinlogBackup": 1,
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
