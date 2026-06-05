# HTTP: UAccount|DescribeUserOperationHistory

产品: mysql | 场景: 共享型实例-单点测试 (mysql/mysql/data (13).json)

```json
{
  "ApiName": "DescribeUserOperationHistory",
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
      "Expected": "DescribeUserOperationHistoryResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "10"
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
  "Name": "获取操作日志",
  "Parameters": {},
  "Payload": {
    "Action": "DescribeUserOperationHistory",
    "BeginTime": "${BeginTime}",
    "EndTime": "${EndTime}",
    "Limit": "${Limit}",
    "Offset": "${Offset}",
    "Region": "${Region}",
    "ResourceId": "${DBId}",
    "Zone": "${Zone}"
  },
  "Product": "UAccount",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
