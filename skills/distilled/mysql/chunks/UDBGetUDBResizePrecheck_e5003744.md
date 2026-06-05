# HTTP: UDB|GetUDBResizePrecheck

产品: mysql | 场景: 批量升降级场景覆盖02-拨测 (mysql/mysql/data (16).json)

```json
{
  "ApiName": "GetUDBResizePrecheck",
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
      "Expected": "GetUDBResizePrecheckResponse",
      "Expression": "Action",
      "Operator": "eq"
    },
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": "1",
      "Expression": "State",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "15"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 20,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "拉取预检查结果且确保正确",
  "Parameters": {},
  "Payload": {
    "Action": "GetUDBResizePrecheck",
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
