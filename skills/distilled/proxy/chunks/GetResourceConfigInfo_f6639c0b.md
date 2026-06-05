# HTTP: |GetResourceConfigInfo

产品: proxy | 场景: udbproxy综合测试 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "",
  "ApiPrefix": "/",
  "Assertion": [
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": 0,
      "Expression": "RetCode",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 2,
      "Expected": "3450001",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 2,
      "Expected": "3450002",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*{[^}]*},\\s*{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "CreatedAt": 1778831729,
  "DelayTime": 0,
  "Dependency": [
    "6"
  ],
  "Domain": "${InternalUrl}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": false,
  "Method": "POST",
  "Name": "计费项验证",
  "Parameters": {},
  "Payload": {
    "Action": "GetResourceConfigInfo",
    "Backend": "UBill",
    "DeletedMark": "${DeletedMark}",
    "OutItemId": "${UDBProxyID}",
    "TopOrganizationId": "${CompanyId}"
  },
  "Product": "",
  "Recycle": false,
  "RetryTime": 0,
  "Tag": [
    "copy"
  ],
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
