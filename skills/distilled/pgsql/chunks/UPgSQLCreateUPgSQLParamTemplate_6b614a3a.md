# HTTP: UPgSQL|CreateUPgSQLParamTemplate

产品: pgsql | 场景: PG综合测试-api-01-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "CreateUPgSQLParamTemplate",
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
      "Expected": "CreateUPgSQLParamTemplateResponse",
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
      "Expression": "GroupID",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "GroupID"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建用户参数模板",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUPgSQLParamTemplate",
    "DBVersion": "${DBVersion}",
    "Description": "",
    "GroupName": "${GroupName}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SrcGroupID": "${SrcGroupID}",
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
