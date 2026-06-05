# HTTP: |IDescribeUDBInstance

产品: mysql | 场景: 容灾测试-登录虚拟机 (mysql/mysql/data (11).json)

```json
{
  "ApiName": "",
  "ApiPrefix": "/",
  "Assertion": [
    {
      "AssertionProperty": 0,
      "AssertionType": 1,
      "Expected": 0,
      "Expression": "RetCode",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "11"
  ],
  "Domain": "${InternalUrl}",
  "Extractor": [
    {
      "Expression": "DataSet.MasterUhostId",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "MasterUhostId"
    },
    {
      "Expression": "DataSet.UcloudadminPassword",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "UcloudadminPassword"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": false,
  "Method": "POST",
  "Name": "拿到UhostID",
  "Parameters": {},
  "Payload": {
    "Action": "IDescribeUDBInstance",
    "Backend": "UDB",
    "DBId": "${DBId}",
    "TopOrganizationId": "${CompanyId}",
    "az_group": "1000001"
  },
  "Product": "",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
