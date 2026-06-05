# HTTP: UMongoDB|RecoverUMongoDBReplSet

产品: mongo | 场景: 副本集全量回归测试-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "RecoverUMongoDBReplSet",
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
      "Expected": "RecoverUMongoDBReplSet",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 60,
  "Dependency": [
    "28"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "TargetClusterId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "BackupClusterId02"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "回档至新实例",
  "Parameters": {},
  "Payload": {
    "Action": "RecoverUMongoDBReplSet",
    "ChargeType": "${ChargeType}",
    "Name": "autotest-回档至新实例",
    "NodeCount": "${NodeCount}",
    "ProjectId": "${ProjectId}",
    "Quantity": 1,
    "RecoverTime": "${EarliestTime}",
    "Region": "${Region}",
    "SourceClusterId": "${ClusterId}",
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
