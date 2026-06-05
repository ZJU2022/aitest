# HTTP: UDBProxy|DisableUDBProxyFlowCtrlRule

产品: mysql | 场景: udbproxy综合测试-绑定多节点 (mysql/mysql/data (8).json)

```json
{
  "ApiName": "DisableUDBProxyFlowCtrlRule",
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
    "50"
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
  "Name": "关闭限流模板",
  "Parameters": {},
  "Payload": {
    "Action": "DisableUDBProxyFlowCtrlRule",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SQLFp": "${SQLFp}",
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
