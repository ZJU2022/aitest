# HTTP: UDB|UpdateUDBInstanceBackupStrategy

产品: mysql | 场景: （备份）基础回归验证03-拨测 (mysql/mysql/data (17).json)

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
  "DelayTime": 5,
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
  "Name": "修改自动备份策略",
  "Parameters": {},
  "Payload": {
    "Action": "UpdateUDBInstanceBackupStrategy",
    "BackupDate": "0011111",
    "BackupMethod": "xtrabackup",
    "BackupTime": 3,
    "BinlogRemoteSaveDays": 0,
    "DBId": "${DBId}",
    "EnableBinlogBackup": false,
    "ForceDump": false,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "UserBucket": "",
    "UserTokenID": "",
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
