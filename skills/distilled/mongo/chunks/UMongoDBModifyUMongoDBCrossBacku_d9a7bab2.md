# HTTP: UMongoDB|ModifyUMongoDBCrossBackupStrategy

产品: mongo | 场景: mongo-跨地域备份 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ModifyUMongoDBCrossBackupStrategy",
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
      "Expected": "ModifyUMongoDBCrossBackupStrategyResponse",
      "Expression": "Action",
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
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 30,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "开启跨地域备份",
  "Parameters": {},
  "Payload": {
    "Action": "ModifyUMongoDBCrossBackupStrategy",
    "BackupEnabled": 1,
    "ClusterId": "${ClusterId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SaveNum": "${SaveNum}",
    "SaveUnit": "${SaveUnit}",
    "TargetRegionCode": "${TargetRegionCode}",
    "Zone": "${Zone}"
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 20,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
