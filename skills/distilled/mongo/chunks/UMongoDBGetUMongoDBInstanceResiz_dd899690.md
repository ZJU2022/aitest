# HTTP: UMongoDB|GetUMongoDBInstanceResizePrice

产品: mongo | 场景: mongo-api覆盖-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "GetUMongoDBInstanceResizePrice",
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
      "Expected": "GetUMongoDBInstanceResizePriceResponse",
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
  "Name": "获取集群配置升降级价格",
  "Parameters": {},
  "Payload": {
    "Action": "GetUMongoDBInstanceResizePrice",
    "ClusterId": "${ClusterId}",
    "DiskSpace": "${ResizeDiskSpace}",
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
