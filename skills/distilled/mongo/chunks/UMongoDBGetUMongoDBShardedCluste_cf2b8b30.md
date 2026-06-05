# HTTP: UMongoDB|GetUMongoDBShardedClusterPrice

产品: mongo | 场景: mongo-api覆盖-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "GetUMongoDBShardedClusterPrice",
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
      "Expected": "GetUMongoDBShardedClusterPriceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "10"
  ],
  "Domain": "${Url}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "获取mongo分片集价格",
  "Parameters": {},
  "Payload": {
    "Action": "GetUMongoDBShardedClusterPrice",
    "ChargeType": "",
    "DBVersion": "${DBVersion}",
    "DiskSpace": "${DiskSpace}",
    "MachineTypeId": "${MachineTypeId}",
    "MongosMachineTypeId": "${MongosMachineTypeId}",
    "MongosNodeCount": "${MongosNodeCount}",
    "NodeCount": "${NodeCount}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ShardCount": "${ShardCount}",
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
