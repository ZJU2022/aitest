# HTTP: UMongoDB|BackupUMongoDBCluster

产品: mongo | 场景: 分片集全量回归测试01-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "BackupUMongoDBCluster",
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
      "Expected": "BackupUMongoDBCluster",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 10,
  "Dependency": [
    "30"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "BackupId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "BackupId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "手动备份",
  "Parameters": {},
  "Payload": {
    "Action": "BackupUMongoDBCluster",
    "BackupMethod": "${BackupMethod}",
    "BackupName": "backup02",
    "ClusterId": "${ClusterId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
