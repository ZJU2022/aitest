# HTTP: UPgSQL|ApplyUPgSQLParamTemplate

产品: pgsql | 场景: PG综合测试-api-01-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "ApplyUPgSQLParamTemplate",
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
      "Expected": "success",
      "Expression": "Message",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "ApplyUPgSQLParamTemplateResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 20,
  "Dependency": [
    "5"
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
  "Name": "参数模板应用到实例",
  "Parameters": {},
  "Payload": {
    "Action": "ApplyUPgSQLParamTemplate",
    "ForceRestart": false,
    "GroupID": "${GroupID}",
    "InstanceID": "${InstanceID}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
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
