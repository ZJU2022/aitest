# HTTP: UMongoDB|ListUMongoDBCrossBackup

产品: mongo | 场景: mongo-跨地域备份 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ListUMongoDBCrossBackup",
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
      "Expected": "ListUMongoDBCrossBackupResponse",
      "Expression": "Action",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "Backup_Success",
      "Expression": "DataSet.#(ClusterId ==\"${ClusterId}\").State",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "7"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DataSet.#(ClusterId ==\"${ClusterId}\").BackupId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "CrossBackupId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 20,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确认目标地域备份成功",
  "Parameters": {},
  "Payload": {
    "Action": "ListUMongoDBCrossBackup",
    "ProjectId": "${ProjectId}",
    "Region": "${TargetRegionCode}",
    "Zone": "${TargetZone}"
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 30,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
