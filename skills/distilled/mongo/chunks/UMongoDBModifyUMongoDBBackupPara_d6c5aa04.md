# HTTP: UMongoDB|ModifyUMongoDBBackupParam

产品: mongo | 场景: 分片集全量回归测试02-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ModifyUMongoDBBackupParam",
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
      "Expected": "\"\"",
      "Expression": "ClusterId",
      "Operator": "ne"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "ModifyUMongoDBBackupParamResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "20"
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
  "Name": "修改分片集自动化备份策略",
  "Parameters": {},
  "Payload": {
    "Action": "ModifyUMongoDBBackupParam",
    "AutoBackupToggleTime": "00:00~01:00",
    "AutoBackupToggleWeek": "3,7,4,2",
    "BackupMethod": "BACKUP_METHOD_LOGIC",
    "ClusterId": "${ClusterId}",
    "Disabled": false,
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
