# HTTP: UMongoDB|RestoreUMongoDBShardedCluster

产品: mongo | 场景: 分片集全量回归测试01-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "RestoreUMongoDBShardedCluster",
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
      "Expected": "RestoreUMongoDBShardedCluster",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 30,
  "Dependency": [
    "33"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "ClusterId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "BackupClusterId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "从备份恢复至新实例",
  "Parameters": {},
  "Payload": {
    "Action": "RestoreUMongoDBShardedCluster",
    "AdminPassword": "${AdminPassword}",
    "BackupId": "${BackupId}",
    "ChargeType": "${ChargeType}",
    "DBVersion": "${DBVersion}",
    "DiskSpace": "${DiskSpace}",
    "ListenPort": 0,
    "MachineTypeId": "${MachineTypeId}",
    "MongosMachineTypeId": "",
    "MongosNodeCount": "${MongosNodeCount}",
    "Name": "autotest-分片集恢复至新实例",
    "NodeCount": "${NodeCount}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ShardCount": "${ShardCount}",
    "SubnetId": "",
    "Tag": "",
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
