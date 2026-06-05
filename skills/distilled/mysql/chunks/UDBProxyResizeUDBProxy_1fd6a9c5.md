# HTTP: UDBProxy|ResizeUDBProxy

产品: mysql | 场景: udbproxy综合测试-绑定多节点 (mysql/mysql/data (8).json)

```json
{
  "ApiName": "ResizeUDBProxy",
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
    "22"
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
  "Name": "规格升级",
  "Parameters": {},
  "Payload": {
    "Action": "ResizeUDBProxy",
    "ChargeType": "${ChargeType}",
    "MachineTypeID": "${ResizeMachineType}",
    "NodeCount": "${NodeCount}",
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
