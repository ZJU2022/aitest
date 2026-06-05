# HTTP: UDB|DeleteUDBInstance

产品: mysql | 场景: 高可用实例计费验证-云盘 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "DeleteUDBInstance",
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
      "Expected": "DeleteUDBInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "7"
  ],
  "Domain": "${Url}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "删除实例",
  "Parameters": {},
  "Payload": {
    "Action": "DeleteUDBInstance",
    "DBId": "${DBId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "UDBCId": "",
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
