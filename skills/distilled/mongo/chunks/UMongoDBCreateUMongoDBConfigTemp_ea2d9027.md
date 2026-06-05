# HTTP: UMongoDB|CreateUMongoDBConfigTemplate

产品: mongo | 场景: 分片集全量回归测试03-新机型 (mongo/mongo/data (10).json)

```json
{
  "ApiName": "CreateUMongoDBConfigTemplate",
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
    "14"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "TemplateId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "TemplateId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建分片集参数模板",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUMongoDBConfigTemplate",
    "BaseTemplateId": "${BaseTemplateId}",
    "ClusterType": "${ClusterType}",
    "Description": "",
    "MongodbVersion": "${DBVersion}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "TemplateName": "${Name}"
  },
  "Product": "UMongoDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
