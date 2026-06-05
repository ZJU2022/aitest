# HTTP: |GetResourceConfigInfo

产品: mongo | 场景: 分片集全量回归测试03-新机型 (mongo/mongo/data (10).json)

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
      "AssertionType": 1,
      "Expected": "GetResourceConfigInfoResponse",
      "Expression": "Action",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 2,
      "Expected": "3310006",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 2,
      "Expected": "3310018",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*{[^}]*},\\s*{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 2,
      "Expected": "3310019",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*(?:{[^}]*},\\s*){2}{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "2"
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
  "Name": "计费项验证～分片集RSSD实例",
  "Parameters": {},
  "Payload": {
    "Action": "GetResourceConfigInfo",
    "Backend": "UBill",
    "DeletedMark": "${DeletedMark}",
    "OutItemId": "${ClusterId}",
    "TopOrganizationId": "${CompanyId}"
  },
  "Product": "",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
