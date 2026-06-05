# HTTP: UMongoDB|GetUMongoDBBackupParam

产品: mongo | 场景: 分片集全量回归测试02-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "GetUMongoDBBackupParam",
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
      "AssertionType": 2,
      "Expected": "3,7,4,2",
      "Expression": "\"AutoBackupToggleWeek\"\\s*:\\s*\"([^\"]+)\"",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "GetUMongoDBBackupParam",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 5,
  "Dependency": [
    "21"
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
  "Name": "确认修改备份策略成功",
  "Parameters": {},
  "Payload": {
    "Action": "GetUMongoDBBackupParam",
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
