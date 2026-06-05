# HTTP: UDB|PromoteUDBSlave

产品: mysql | 场景: （只读从库）基础回归验证02-拨测 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "PromoteUDBSlave",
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
      "Expected": "PromoteUDBSlaveResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 60,
  "Dependency": [
    "34"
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
  "Name": "提升从库为主库",
  "Parameters": {},
  "Payload": {
    "Action": "PromoteUDBSlave",
    "DBId": "${SlaveDBId}",
    "IsForce": false,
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
