# HTTP: UMongoDB|RestoreUMongoDBReplsetByCB

产品: mongo | 场景: mongo-跨地域备份 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "RestoreUMongoDBReplsetByCB",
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
      "Expected": "RestoreUMongoDBReplsetByCBResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "8"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "ClusterId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "BackupClusterId"
    },
    {
      "Expression": "RestoreId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "RestoreId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "目标地域-从备份恢复至新实例",
  "Parameters": {},
  "Payload": {
    "Action": "RestoreUMongoDBReplsetByCB",
    "AdminPassword": "${AdminPassword}",
    "ChargeType": "${ChargeType}",
    "CrossBackupId": "${CrossBackupId}",
    "DBVersion": "${DBVersion}",
    "DiskSpace": "${DiskSpace}",
    "MachineTypeId": "${MachineTypeId}",
    "Name": "autotest-备份恢复至新实例-跨地域",
    "NodeCount": "${NodeCount}",
    "ProjectId": "${ProjectId}",
    "Quantity": 1,
    "Region": "${TargetRegionCode}",
    "SubnetId": "",
    "Tag": "",
    "VPCId": "",
    "Zone": "${TargetZone}"
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
