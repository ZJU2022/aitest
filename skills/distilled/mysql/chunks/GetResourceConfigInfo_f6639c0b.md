# HTTP: |GetResourceConfigInfo

产品: mysql | 场景: （备份）基础回归验证03-拨测 (mysql/mysql/data (17).json)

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
      "Expected": "301073",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 2,
      "Expected": "301074",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*{[^}]*},\\s*{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 2,
      "Expected": "301075",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*(?:{[^}]*},\\s*){2}{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "10"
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
  "Name": "计费项验证～新单点实例",
  "Parameters": {},
  "Payload": {
    "Action": "GetResourceConfigInfo",
    "Backend": "UBill",
    "DeletedMark": "${DeletedMark}",
    "OutItemId": "${DBId}",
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
