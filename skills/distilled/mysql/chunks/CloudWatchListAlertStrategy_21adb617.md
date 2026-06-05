# HTTP: CloudWatch|ListAlertStrategy

产品: mysql | 场景: udbproxy综合测试-5月 (mysql/mysql/data (8).json)

```json
{
  "ApiName": "ListAlertStrategy",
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
      "Expected": "ListAlertStrategyResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "CreatedAt": 1778049197,
  "DelayTime": 0,
  "Dependency": [
    "10"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "Data.0.AlertStrategyID",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 2,
      "ExtractorType": 1,
      "TargetVariableName": "AlertStrategyID"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "获取告警策略ID",
  "Parameters": {},
  "Payload": {
    "Action": "ListAlertStrategy",
    "Filter": {
      "ProductTypes": [
        "${ProductTypes}"
      ]
    },
    "Limit": 100,
    "Offset": 0,
    "ProjectId": "${ProjectId}"
  },
  "Product": "CloudWatch",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
