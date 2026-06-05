# HTTP: UDB|DescribeUDBLogPackage

产品: mysql | 场景: 日志场景覆盖03-拨测 (mysql/mysql/data (15).json)

```json
{
  "ApiName": "DescribeUDBLogPackage",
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
      "Expected": "Success",
      "Expression": "DataSet.0.State",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "DescribeUDBLogPackageResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "14"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DataSet.0.BackupId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "SlowlogBackupId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 30,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确定慢日志打包成功且获得Id",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUDBLogPackage",
    "BeginTime": 0,
    "DBId": "${DBId}",
    "EndTime": 0,
    "Limit": 1000,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Type": 3,
    "Types.0": 0,
    "Zone": "${Zone}"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 10,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
