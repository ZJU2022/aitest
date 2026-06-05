# HTTP: UMongoDB|ListUMongoDBInstances

产品: mongo | 场景: 自动回收-mongo (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ListUMongoDBInstances",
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
      "Expected": "ListUMongoDBInstancesResponse",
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
      "Expression": "DataSet.#(Name%\"*autotest*\")#.ClusterId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 0,
      "ExtractorType": 1,
      "TargetVariableName": "ClusterIds"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "当前存在的mongo资源",
  "Parameters": {},
  "Payload": {
    "Action": "ListUMongoDBInstances",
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
