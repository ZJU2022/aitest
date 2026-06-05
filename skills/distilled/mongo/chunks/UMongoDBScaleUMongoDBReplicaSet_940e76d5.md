# HTTP: UMongoDB|ScaleUMongoDBReplicaSet

产品: mongo | 场景: 副本集全量回归测试-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ScaleUMongoDBReplicaSet",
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
      "Expected": "ScaleUMongoDBReplicaSet",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 5,
  "Dependency": [
    "30"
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
  "Name": "扩大节点数量",
  "Parameters": {},
  "Payload": {
    "Action": "ScaleUMongoDBReplicaSet",
    "ClusterId": "${ClusterId}",
    "NodeCount": "5",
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
