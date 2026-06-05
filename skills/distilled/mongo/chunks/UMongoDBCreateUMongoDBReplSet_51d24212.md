# HTTP: UMongoDB|CreateUMongoDBReplSet

产品: mongo | 场景: mongo-api覆盖-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "CreateUMongoDBReplSet",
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
      "Expected": "CreateUMongoDBReplSet",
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
      "Expression": "ClusterId",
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
  "Name": "创建mongo副本集",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUMongoDBReplSet",
    "AdminPassword": "${AdminPassword}",
    "ChargeType": "${ChargeType}",
    "DBVersion": "${DBVersion}",
    "DiskSpace": "${DiskSpace}",
    "EnableIPv6": false,
    "ListenPort": "${ListenPort}",
    "MachineTypeId": "${MachineTypeId}",
    "Name": "${Name}",
    "NodeCount": "${NodeCount}",
    "ProjectId": "${ProjectId}",
    "Quantity": 1,
    "Region": "${Region}",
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
