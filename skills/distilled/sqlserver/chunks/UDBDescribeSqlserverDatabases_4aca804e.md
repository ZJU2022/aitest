# HTTP: UDB|DescribeSqlserverDatabases

产品: sqlserver | 场景: SQLServer综合测试-新 (sqlserver/sqlserver/data (9).json)

```json
{
  "ApiName": "DescribeSqlserverDatabases",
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
      "Expected": "DescribeSqlserverDatabasesResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "38"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DataSet.0.DBName",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "DBName"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "查询数据库列表",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeSqlserverDatabases",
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
