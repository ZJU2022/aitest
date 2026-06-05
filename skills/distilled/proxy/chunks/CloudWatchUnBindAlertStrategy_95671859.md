# HTTP: CloudWatch|UnBindAlertStrategy

产品: proxy | 场景: udbproxy综合测试-绑定多节点 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "UnBindAlertStrategy",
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
      "Expected": "UnBindAlertStrategyResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "62"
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
  "Name": "解绑告警策略",
  "Parameters": {},
  "Payload": {
    "Action": "UnBindAlertStrategy",
    "AlertStrategyIDs": [
      "${AlertStrategyID}"
    ],
    "ProductKey": "udbproxymember",
    "ProjectId": "${ProjectId}",
    "Resources": [
      "${NodeID}"
    ]
  },
  "Product": "CloudWatch",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
