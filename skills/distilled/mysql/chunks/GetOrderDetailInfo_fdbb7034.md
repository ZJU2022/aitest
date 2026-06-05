# HTTP: |GetOrderDetailInfo

产品: mysql | 场景: 单点实例计费验证 (mysql/mysql/data (17).json)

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
      "Expected": "${ExpectPrice}",
      "Expression": "OrderInfos.0.Amount",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "4"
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
  "Name": "计费项验证～落单价格正常",
  "Parameters": {},
  "Payload": {
    "Action": "GetOrderDetailInfo",
    "Backend": "UBillGo",
    "ItemIds": [
      "${DBId}"
    ],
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
