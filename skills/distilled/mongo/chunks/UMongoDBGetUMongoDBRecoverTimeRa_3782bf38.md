# HTTP: UMongoDB|GetUMongoDBRecoverTimeRange

产品: mongo | 场景: 副本集全量回归测试-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "GetUMongoDBRecoverTimeRange",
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
      "Expected": "GetUMongoDBRecoverTimeRange",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "27"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "EarliestTime",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "EarliestTime"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "获取mongodb可回档时间范围",
  "Parameters": {},
  "Payload": {
    "Action": "GetUMongoDBRecoverTimeRange",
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
