# HTTP: UDB|CheckUDBResizeInBatch

产品: mysql | 场景: 批量升降级场景覆盖02-拨测 (mysql/mysql/data (16).json)

```json
{
  "ApiName": "CheckUDBResizeInBatch",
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
      "Expected": "CheckUDBResizeInBatchResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "12",
    "14"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "TaskId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "TaskId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "批量升降级预检查",
  "Parameters": {},
  "Payload": {
    "Action": "CheckUDBResizeInBatch",
    "DBIds": [
      "${SlaveDBId}",
      "${DBId}",
      "${DBId02}"
    ],
    "DiskSpace": "${ResizeDiskspace}",
    "MachineType": "${ResizeMachineType}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ResizeType": 0,
    "TaskId": "",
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
