# HTTP: UMongoDB|DeleteUMongoDBShardedCluster

产品: mongo | 场景: 自动回收-mongo (mongo/mongo/data (10).json)

```json
{
  "ApiName": "DeleteUMongoDBShardedCluster",
  "ApiPrefix": "/",
  "Assertion": [
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": 0,
      "Expression": "RetCode",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 10,
  "Dependency": [
    "4"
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
  "Name": "删除分片集集群",
  "Parameters": {},
  "Payload": {
    "Action": "DeleteUMongoDBShardedCluster",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ShardedClusterId": "${Current_ClusterId}",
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
