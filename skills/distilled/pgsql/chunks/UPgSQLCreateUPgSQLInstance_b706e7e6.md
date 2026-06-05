# HTTP: UPgSQL|CreateUPgSQLInstance

产品: pgsql | 场景: PG综合测试-api-01-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "CreateUPgSQLInstance",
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
      "Expected": "CreateUPgSQLInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "3"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "InstanceID",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "InstanceID"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "创建单点DB",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUPgSQLInstance",
    "AdminPassword": "${AdminPassword}",
    "ChargeType": "${ChargeType}",
    "DBVersion": "${DBVersion}",
    "DiskSpace": "${DiskSpace}",
    "InstanceMode": "${InstanceMode}",
    "MachineType": "${MachineType}",
    "Name": "${Name}",
    "ParamGroupID": "${SrcGroupID}",
    "Port": "${Port}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "SubnetID": "${SubnetId}",
    "VPCID": "${VPCId}",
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
