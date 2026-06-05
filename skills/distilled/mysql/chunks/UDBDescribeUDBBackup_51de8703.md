# HTTP: UDB|DescribeUDBBackup

产品: mysql | 场景: （备份）基础回归验证03-拨测 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "DescribeUDBBackup",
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
      "Expected": "DescribeUDBBackupResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "15"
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
  "Name": "列出已有备份",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUDBBackup",
    "BackupId": 0,
    "BackupType": 0,
    "BeginTime": 0,
    "ClassType": "",
    "DBId": "${DBId}",
    "EndTime": 0,
    "Limit": 0,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
