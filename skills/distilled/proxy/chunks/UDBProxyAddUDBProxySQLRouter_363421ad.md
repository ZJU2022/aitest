# HTTP: UDBProxy|AddUDBProxySQLRouter

产品: proxy | 场景: udbproxy综合测试-绑定多节点 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "AddUDBProxySQLRouter",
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
    "53"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "SQLMd5",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "SQLMd5-1"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建SQL路由-主库",
  "Parameters": {},
  "Payload": {
    "Action": "AddUDBProxySQLRouter",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "RouterType": "master",
    "SQLContent": "c2VsZWN0ICogZnJvbSB1c2Vy",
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
