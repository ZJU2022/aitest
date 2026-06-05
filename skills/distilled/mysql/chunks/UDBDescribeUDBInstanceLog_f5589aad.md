# HTTP: UDB|DescribeUDBInstanceLog

产品: mysql | 场景: 共享型实例-单点测试 (mysql/mysql/data (13).json)

```json
{
  "ApiName": "DescribeUDBInstanceLog",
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
      "Expected": "\"\"",
      "Expression": "Log",
      "Operator": "ne"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "11"
  ],
  "Domain": "${Url}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 10,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "查询历史错误日志",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUDBInstanceLog",
    "BeginTime": "${GetTimestamp()}",
    "DBId": "${DBId}",
    "EndTime": "${Eval(${GetTimestamp()}+2000)}",
    "LogType": "error",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "Zone": "${Zone}"
  },
  "Product": "UDB",
  "Recycle": false,
  "RetryTime": 10,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
