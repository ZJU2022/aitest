# HTTP: UMongoDB|ResizeUMongoDBInstance

产品: mongo | 场景: 分片集全量回归测试01-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ResizeUMongoDBInstance",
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
      "Expected": "ResizeUMongoDBInstanceResponse",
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
  "Name": "数据节点升级至4C8G",
  "Parameters": {},
  "Payload": {
    "Action": "ResizeUMongoDBInstance",
    "ClusterId": "${ClusterId}",
    "DiskSpace": "${DiskSpace}",
    "MachineTypeId": "${ResizeMachineTypeId}",
    "MongosMachineTypeId": "",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}"
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
