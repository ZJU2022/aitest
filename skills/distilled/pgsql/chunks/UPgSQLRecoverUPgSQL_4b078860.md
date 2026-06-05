# HTTP: UPgSQL|RecoverUPgSQL

产品: pgsql | 场景: PG综合测试-新机型 (pgsql/pgsql/data (6).json)

```json
{
  "ApiName": "RecoverUPgSQL",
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
      "Expected": "RecoverUPgSQLResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Dependency": [
    "37"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "InstanceID",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "BackupInstanceID"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "从备份恢复至新实例",
  "Parameters": {},
  "Payload": {
    "Action": "RecoverUPgSQL",
    "AdminPassword": "${AdminPassword}",
    "BackupID": "${BackupID}",
    "ChargeType": "${ChargeType}",
    "DBVersion": "${DBVersion}",
    "DiskSpace": "${DiskSpace}",
    "InstanceMode": "${InstanceMode}",
    "MachineType": "${MachineType}",
    "Name": "autotest-从备份创建",
    "ParamGroupID": "${SrcGroupID}",
    "Port": "${Port}",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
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
