# HTTP: UMongoDB|ModifyUMongoDBCfgTempItem

产品: mongo | 场景: 分片集全量回归测试03-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "ModifyUMongoDBCfgTempItem",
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
    "16"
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
  "Name": "修改模板项",
  "Parameters": {},
  "Payload": {
    "Action": "ModifyUMongoDBCfgTempItem",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "TemplateId": "${TemplateId}",
    "TemplateItems": [
      {
        "ConfigName": "${ConfigName}",
        "ConfigValue": "${ResizeConfigValue}",
        "NodeType": "${NodeType}"
      }
    ]
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
