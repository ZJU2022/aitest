# HTTP: UDB|DescribeUDBInstance

产品: sqlserver | 场景: 自动回收-sqlserver (sqlserver/sqlserver/data (9).json)

```json
{
  "ApiName": "DescribeUDBInstance",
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
      "Expected": "DescribeUDBInstanceResponse",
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
      "Expression": "DataSet.#(Name%\"*autotest*\")#.DBId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 0,
      "ExtractorType": 1,
      "TargetVariableName": "DBIds"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "当前存在的sqlserver实例",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUDBInstance",
    "ClassType": "sqlserver",
    "Limit": 1000,
    "Offset": 0,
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
