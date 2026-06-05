# HTTP: UDBProxy|DeleteUDBProxyNode

产品: proxy | 场景: udbproxy综合测试-绑定多节点 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "DeleteUDBProxyNode",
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
    "28"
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
  "Name": "缩容节点",
  "Parameters": {},
  "Payload": {
    "Action": "DeleteUDBProxyNode",
    "ID": "${AddNodeID}",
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
