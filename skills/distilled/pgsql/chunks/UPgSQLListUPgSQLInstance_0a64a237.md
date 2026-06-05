# HTTP: UPgSQL|ListUPgSQLInstance

产品: pgsql | 场景: 自动回收-pg (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "ListUPgSQLInstance",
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
      "Expected": "ListUPgSQLInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "\"DataSet\"\\s*:\\s*(null|\\[.*\\]|\\{.*\\})",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 0,
      "ExtractorType": 2,
      "TargetVariableName": "DataSet"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "查询当前列表",
  "Parameters": {},
  "Payload": {
    "Action": "ListUPgSQLInstance",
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
