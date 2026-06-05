# HTTP: UDB|GetUDBResizeTask

产品: mysql | 场景: 批量升降级场景覆盖02-拨测 (mysql/mysql/data (16).json)

```json
{
  "ApiName": "GetUDBResizeTask",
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
      "Expected": 5,
      "Expression": "State",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "GetUDBResizeTaskResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "17"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 100,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "确认升降级成功",
  "Parameters": {},
  "Payload": {
    "Action": "GetUDBResizeTask",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "TaskId": "${TaskId}",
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
