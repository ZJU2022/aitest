# HTTP: UDBProxy|RestartUDBProxy

产品: proxy | 场景: udbproxy综合测试-绑定多节点 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "RestartUDBProxy",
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
    "19"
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
  "Name": "重启代理",
  "Parameters": {},
  "Payload": {
    "Action": "RestartUDBProxy",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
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
