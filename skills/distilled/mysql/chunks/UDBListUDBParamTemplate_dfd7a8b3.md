# HTTP: UDB|ListUDBParamTemplate

产品: mysql | 场景: 高可用实例计费验证-云盘 (mysql/mysql/data (17).json)

```json
{
  "ApiName": "ListUDBParamTemplate",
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
      "Expected": "ListUDBParamTemplateResponse",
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
      "Expression": "DataSet.0.Id",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 0,
      "ExtractorType": 1,
      "TargetVariableName": "GroupId01"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "拿到GroupId",
  "Parameters": {},
  "Payload": {
    "Action": "ListUDBParamTemplate",
    "DBVersion": "${DBTypeId}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "TemplateType": 0,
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
