# HTTP: UMongoDB|CreateUMongoDBShardedCluster

产品: mongo | 场景: 分片集全量回归测试03-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "CreateUMongoDBShardedCluster",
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
      "Expected": "CreateUMongoDBShardedCluster",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "ShardedClusterId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "ClusterId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建mongo分片集",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUMongoDBShardedCluster",
    "AdminPassword": "${AdminPassword}",
    "ChargeType": "${ChargeType}",
    "DBVersion": "${DBVersion}",
    "DiskSpace": "${DiskSpace}",
    "EnableIPv6": false,
    "ListenPort": "${ListenPort}",
    "MachineTypeId": "${MachineTypeId}",
    "MongosMachineTypeId": "${MongosMachineTypeId}",
    "MongosNodeCount": "${MongosNodeCount}",
    "Name": "${Name}",
    "NodeCount": "${NodeCount}",
    "ProjectId": "${ProjectId}",
    "Quantity": "${Quantity}",
    "Region": "${Region}",
    "ShardCount": "${ShardCount}",
    "SubnetId": "",
    "Tag": "",
    "TemplateId": "",
    "VPCId": "",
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
