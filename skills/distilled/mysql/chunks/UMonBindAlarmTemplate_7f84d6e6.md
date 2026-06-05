# HTTP: UMon|BindAlarmTemplate

产品: mysql | 场景: 基础回归验证06-拨测-补充 (mysql/mysql/data (13).json)

```json
{
  "ApiName": "BindAlarmTemplate",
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
      "Expected": "BindAlarmTemplateResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "27"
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
  "Name": "修改告警模板",
  "Parameters": {},
  "Payload": {
    "Action": "BindAlarmTemplate",
    "AlarmTemplateId": "${AlarmTemplateId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ResourceId.0": "${DBId}",
    "ResourceType": "udb",
    "Zone": "${Zone}"
  },
  "Product": "UMon",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
