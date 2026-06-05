# HTTP: UPgSQL|CreateUPgSQLReadonly

产品: pgsql | 场景: PG综合测试-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "CreateUPgSQLReadonly",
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
      "Expected": "CreateUPgSQLReadonlyResponse",
      "Expression": "Action",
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
  "Extractor": [
    {
      "Expression": "InstanceID",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "ReadOnlyInstanceID"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建从库",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUPgSQLReadonly",
    "ChargeType": "${ChargeType}",
    "DiskSpace": "${DiskSpace}",
    "MachineType": "${MachineType}",
    "Name": "autotest-readonly",
    "Port": "${Port}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SrcInstanceID": "${InstanceID}",
    "SubnetID": "",
    "VPCID": "",
    "Zone": "${Zone}"
  },
  "Product": "UPgSQL",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
