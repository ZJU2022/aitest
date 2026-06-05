# HTTP: UDB|UpdateUDBInstanceParamGroup

产品: mysql | 场景: 容灾05-链接数耗尽 (mysql/mysql/data (11).json)

```json
{
  "ApiName": "UpdateUDBInstanceParamGroup",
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
      "Expected": "UpdateUDBInstanceParamGroupResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "11"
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
  "Name": "修改最大连接数",
  "Parameters": {},
  "Payload": {
    "Action": "UpdateUDBInstanceParamGroup",
    "DBId": "${DBId}",
    "ForceRestart": false,
    "Params": [
      {
        "Name": "max_connections",
        "Value": "1"
      }
    ],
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
