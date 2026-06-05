# HTTP: UMongoDB|ScaleUMongoDBShardedCluster

产品: mongo | 场景: 分片集全量回归测试02-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ScaleUMongoDBShardedCluster",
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
      "Expected": "ScaleUMongoDBShardedCluster",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "22"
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
  "Name": "mongo扩充至3个",
  "Parameters": {},
  "Payload": {
    "Action": "ScaleUMongoDBShardedCluster",
    "ClusterId": "${ClusterId}",
    "Count": 3,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ScaleType": "Mongos",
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
