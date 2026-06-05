# HTTP: UDBProxy|ModifyUDBProxySQLRouter

产品: mysql | 场景: udbproxy综合测试-绑定多节点 (mysql/mysql/data (8).json)

```json
{
  "ApiName": "ModifyUDBProxySQLRouter",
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
    "54"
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
  "Name": "编辑路由类型为只读从库",
  "Parameters": {},
  "Payload": {
    "Action": "ModifyUDBProxySQLRouter",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "RouterType": "slave",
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
