# HTTP: UDB|RemakeUDBInstancePreCheck

产品: mysql | 场景: 重做备库场景覆盖-拨测 (mysql/mysql/data (16).json)

```json
{
  "ApiName": "RemakeUDBInstancePreCheck",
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
      "Expected": 1,
      "Expression": "RemakeState",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "RemakeUDBInstancePreCheckResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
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
  "Name": "重做备库预检查",
  "Parameters": {},
  "Payload": {
    "Action": "RemakeUDBInstancePreCheck",
    "DBId": "${DBId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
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
