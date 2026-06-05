# HTTP: UDB|DescribeUDBInstance

产品: mysql | 场景: （单点升高可用）基础回归验证05-拨测 (mysql/mysql/data (17).json)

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
  "Dependency": [
    "16"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "DataSet.0.VirtualIP",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "VirtualIP"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "获取实例内网ip",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUDBInstance",
    "ClassType": "",
    "DBId": "${DBId}",
    "IncludeSlaves": false,
    "IsInUDBC": false,
    "Limit": 0,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Tag": "",
    "UDBCId": "",
    "VPCId": "",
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
