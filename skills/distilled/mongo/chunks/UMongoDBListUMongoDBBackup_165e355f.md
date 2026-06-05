# HTTP: UMongoDB|ListUMongoDBBackup

产品: mongo | 场景: 分片集全量回归测试01-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ListUMongoDBBackup",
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
      "Expected": "Backup_Success",
      "Expression": "\"DataSet\"\\s*:\\s*\\[\\s*\\{\\s*[^}]*?\"State\"\\s*:\\s*\"([^\"]+)\"",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "ListUMongoDBBackup",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "31"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 10,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确认备份成功",
  "Parameters": {},
  "Payload": {
    "Action": "ListUMongoDBBackup",
    "ClusterId": "${ClusterId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 30,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
