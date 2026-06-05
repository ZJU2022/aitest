# HTTP: UDB|ModifyUDBInstanceSSL

产品: mysql | 场景: 基础回归验证01-拨测 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "ModifyUDBInstanceSSL",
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
      "Expected": "ModifyUDBInstanceSSLResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 5,
  "Dependency": [
    "10"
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
  "Name": "开启SSL",
  "Parameters": {},
  "Payload": {
    "Action": "ModifyUDBInstanceSSL",
    "DBId": "${DBId}",
    "EnableSSL": 2,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ValidTime": 1,
    "Zone": "${Zone}"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
