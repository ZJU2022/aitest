# HTTP: UMongoDB|ListUMongoDBMachineSpecByCluster

产品: mongo | 场景: 分片集全量回归测试01-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ListUMongoDBMachineSpecByCluster",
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
  "DelayTime": 0,
  "Dependency": [
    "2"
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
  "Name": "获取升降级支持机器类型",
  "Parameters": {},
  "Payload": {
    "Action": "ListUMongoDBMachineSpecByCluster",
    "BackupId": "",
    "ClassType": "",
    "ClusterId": "${ClusterId}",
    "DiskType": "",
    "NodeType": "DataNode",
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
