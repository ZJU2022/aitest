# HTTP: UMongoDB|ModifyUMongoDBClusterConfig

产品: mongo | 场景: 分片集全量回归测试03-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ModifyUMongoDBClusterConfig",
  "ApiPrefix": "/",
  "Assertion": [
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": 0,
      "Expression": "RetCode",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "11"
  ],
  "Domain": "${Url}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "修改任一参数的值",
  "Parameters": {},
  "Payload": {
    "Action": "ModifyUMongoDBClusterConfig",
    "ClusterId": "${ClusterId}",
    "Configs": [
      {
        "ConfigId": "${ConfigId}",
        "ConfigValue": "${ResizeConfigValue}",
        "NodeType": "${NodeType}"
      }
    ],
    "ForceRestart": true,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}"
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
