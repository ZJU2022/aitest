# HTTP: |StartUHostInstance

产品: mysql | 场景: 容灾06非running状态不触发自动容灾- (mysql/mysql/data (11).json)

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
    "16"
  ],
  "Domain": "${InternalUrl}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": false,
  "Method": "POST",
  "Name": "开启Uhost ",
  "Parameters": {},
  "Payload": {
    "Action": "StartUHostInstance",
    "Backend": "UHost",
    "Region": "cn-bj2",
    "TopOrganizationId": "${CompanyId}",
    "UHostId": "${MasterUhostId}",
    "az_group": 1000001
  },
  "Product": "",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
