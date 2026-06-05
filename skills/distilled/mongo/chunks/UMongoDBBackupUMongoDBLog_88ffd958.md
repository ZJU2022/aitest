# HTTP: UMongoDB|BackupUMongoDBLog

产品: mongo | 场景: 分片集全量回归测试02-新-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "BackupUMongoDBLog",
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
      "Expected": "BackupUMongoDBLog",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "12"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "Id",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "ErrlogId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "打包错误日志",
  "Parameters": {},
  "Payload": {
    "Action": "BackupUMongoDBLog",
    "Begin": "${GetTimestamp()}",
    "ClusterId": "${ClusterId}",
    "End": "${Eval(${GetTimestamp()}+10000)}",
    "LogType": "ErrorLog",
    "Name": "错误日志241212142849",
    "NodeId": "${NodeId}",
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
