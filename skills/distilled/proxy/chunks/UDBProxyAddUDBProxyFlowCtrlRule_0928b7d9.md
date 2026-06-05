# HTTP: UDBProxy|AddUDBProxyFlowCtrlRule

产品: proxy | 场景: udbproxy综合测试-绑定多节点 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "AddUDBProxyFlowCtrlRule",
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
    "48"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "SQLFp",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "SQLFp"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建SQL限流模板",
  "Parameters": {},
  "Payload": {
    "Action": "AddUDBProxyFlowCtrlRule",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SQLContent": "c2VsZWN0ICogZnJvbSB1c2Vy",
    "Threshold": "${Threshold}",
    "UDBProxyID": "${UDBProxyID}",
    "Zone": "${Zone}"
  },
  "Product": "UDBProxy",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
