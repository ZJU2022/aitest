# HTTP: UMongoDB|DescribeUMongoDBBackupURL

产品: mongo | 场景: 分片集全量回归测试02-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "DescribeUMongoDBBackupURL",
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
      "Expected": "",
      "Expression": "InternetAddress",
      "Operator": "ne"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "DescribeUMongoDBBackupURL",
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
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "获取下载链接",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUMongoDBBackupURL",
    "BackupId": "",
    "ClusterId": "${ClusterId}",
    "PackageId": "${ErrlogId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ValidTime": 0,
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
