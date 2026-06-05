# HTTP: UPgSQL|RestartUPgSQLInstance

产品: pgsql | 场景: PG综合测试-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "RestartUPgSQLInstance",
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
      "Expected": "RestartUPgSQLInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "13"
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
  "Name": "重启实例",
  "Parameters": {},
  "Payload": {
    "Action": "RestartUPgSQLInstance",
    "ForceToRestart": false,
    "InstanceID": "${InstanceID}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "RestartHost": false,
    "Zone": "${Zone}"
  },
  "Product": "UPgSQL",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
