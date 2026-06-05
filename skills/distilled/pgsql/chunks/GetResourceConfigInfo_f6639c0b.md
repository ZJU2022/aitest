# HTTP: |GetResourceConfigInfo

产品: pgsql | 场景: PG综合测试-新机型 (pgsql/pgsql/data (6).json)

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
      "Expected": "3470004",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 2,
      "Expected": "3470005",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*{[^}]*},\\s*{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 2,
      "Expected": "3470006",
      "Expression": "\"ResourceInfos\":\\s*\\[\\s*(?:{[^}]*},\\s*){2}{[^}]*\"ProductId\":\\s*(\\d+)",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "8"
  ],
  "Domain": "${InternalUrl}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": false,
  "Method": "POST",
  "Name": "计费项验证～单点实例",
  "Parameters": {},
  "Payload": {
    "Action": "GetResourceConfigInfo",
    "Backend": "UBill",
    "DeletedMark": "${DeletedMark}",
    "OutItemId": "${InstanceID}",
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
