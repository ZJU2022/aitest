# HTTP: UMongoDB|RestoreUMongoDBReplSet

产品: mongo | 场景: 副本集全量回归测试-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "RestoreUMongoDBReplSet",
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
      "Expected": "RestoreUMongoDBReplSet",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "25"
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
    "Action": "RestoreUMongoDBReplSet",
    "AdminPassword": "${AdminPassword}",
    "BackupId": "${BackupId}",
    "ChargeType": "${ChargeType}",
    "DBVersion": "${DBVersion}",
    "DiskSpace": "${DiskSpace}",
    "MachineTypeId": "${MachineTypeId}",
    "Name": "autotest-从备份恢复至新实例",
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
