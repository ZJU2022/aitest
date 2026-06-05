# HTTP: UDBProxy|AddUDBProxyNode

产品: mysql | 场景: udbproxy综合测试-绑定多节点 (mysql/mysql/data (8).json)

```json
{
  "ApiName": "AddUDBProxyNode",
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
    "26"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "NodeIDSet.0",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "AddNodeID"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "扩容节点",
  "Parameters": {},
  "Payload": {
    "Action": "AddUDBProxyNode",
    "AlertStrategyIDList.0": "${AlertStrategyID}",
    "ChargeType": "${ChargeType}",
    "Count": 1,
    "ProjectId": "${ProjectId}",
    "Quantity": 1,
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
