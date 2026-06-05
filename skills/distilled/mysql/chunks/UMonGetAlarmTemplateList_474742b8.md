# HTTP: UMon|GetAlarmTemplateList

产品: mysql | 场景: 基础回归验证06-拨测-补充 (mysql/mysql/data (13).json)

```json
{
  "ApiName": "GetAlarmTemplateList",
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
      "Expected": "GetAlarmTemplateListResponse",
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
  "Extractor": [
    {
      "Expression": "DataSet.0.AlarmTemplateId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 3,
      "ExtractorType": 1,
      "TargetVariableName": "AlarmTemplateId"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "获取告警模板Id",
  "Parameters": {},
  "Payload": {
    "Action": "GetAlarmTemplateList",
    "Limit": 10,
    "Offset": 0,
    "ProjectId": "${ProjectId}",
    "Region": "${Region}"
  },
  "Product": "UMon",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
