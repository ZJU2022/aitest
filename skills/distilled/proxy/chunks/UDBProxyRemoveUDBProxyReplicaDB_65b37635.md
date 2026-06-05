# HTTP: UDBProxy|RemoveUDBProxyReplicaDB

产品: proxy | 场景: udbproxy综合测试-绑定多节点 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "RemoveUDBProxyReplicaDB",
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
    "44"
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
  "Name": "移除从库的代理",
  "Parameters": {},
  "Payload": {
    "Action": "RemoveUDBProxyReplicaDB",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "UDBProxyID": "${UDBProxyID}",
    "UDBReplicaID": "${SlaveDBId}",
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
