# HTTP: UDBProxy|StopUDBProxy

产品: proxy | 场景: 自动回收-mysql、udbproxy (proxy/proxy/data (8).json)

```json
{
  "ApiName": "StopUDBProxy",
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
    "9"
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
  "Name": "关闭代理",
  "Parameters": {},
  "Payload": {
    "Action": "StopUDBProxy",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "UDBProxyID": "${ProxyID}",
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
