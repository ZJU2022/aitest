# HTTP: UMongoDB|RestartUMongoDBCluster

产品: mongo | 场景: 分片集全量回归测试03-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "RestartUMongoDBCluster",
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
      "Expected": "RestartUMongoDBClusterResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 3,
  "Dependency": [
    "2"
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
  "Name": "重启集群",
  "Parameters": {},
  "Payload": {
    "Action": "RestartUMongoDBCluster",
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
