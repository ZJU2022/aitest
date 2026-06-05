# HTTP: UPgSQL|ListUPgSQLLog

产品: pgsql | 场景: PG综合测试-api-01-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "ListUPgSQLLog",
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
      "Expected": "ListUPgSQLLogResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "5"
  ],
  "Domain": "${Url}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 15,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "获取数据库日志",
  "Parameters": {},
  "Payload": {
    "Action": "ListUPgSQLLog",
    "BeginTime": "${GetTimestamp()}",
    "EndTime": "${Eval(${GetTimestamp()}+10000)}",
    "InstanceID": "${InstanceID}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UPgSQL",
  "Recycle": false,
  "RetryTime": 20,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
