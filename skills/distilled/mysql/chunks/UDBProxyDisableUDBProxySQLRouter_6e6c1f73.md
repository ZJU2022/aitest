# HTTP: UDBProxy|DisableUDBProxySQLRouter

产品: mysql | 场景: udbproxy综合测试-绑定多节点 (mysql/mysql/data (8).json)

```json
{
  "ApiName": "DisableUDBProxySQLRouter",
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
    "55"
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
  "Name": "关闭路由",
  "Parameters": {},
  "Payload": {
    "Action": "DisableUDBProxySQLRouter",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SQLMd5": "${SQLMd5-1}",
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
