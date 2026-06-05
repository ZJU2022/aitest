# HTTP: UMongoDB|GetUMongoDBCrossBackupStrategy

产品: mongo | 场景: mongo-跨地域备份 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "GetUMongoDBCrossBackupStrategy",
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
      "Expected": "GetUMongoDBCrossBackupStrategyResponse",
      "Expression": "Action",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "${resizeSaveNum}",
      "Expression": "SaveNum",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "4"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 30,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确认修改成功",
  "Parameters": {},
  "Payload": {
    "Action": "GetUMongoDBCrossBackupStrategy",
    "ClusterId": "${ClusterId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 20,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
