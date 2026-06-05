# HTTP: UDB|AddUDBScheduleTask

产品: mysql | 场景: 定时_存转新升降级 (mysql/mysql/data.json)

```json
{
  "ApiName": "AddUDBScheduleTask",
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
  "DelayTime": 30,
  "Dependency": [
    "10"
  ],
  "Domain": "${Url}",
  "Extractor": null,
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "规格升级，磁盘降级-定时",
  "Parameters": {},
  "Payload": {
    "Action": "AddUDBScheduleTask",
    "DBId": "${DBId}",
    "OperationType": "resize",
    "ProjectId": "${ProjectId}",
    "Region": "${Region}",
    "ScheduleMetaData": "%7B%22Action%22:%22ResizeUDBInstance%22,%22DBId%22:%22${DBId}%22,%22DiskSpace%22:%22${ResizeDiskSpace}%22,%22InstanceMode%22:%22${InstanceMode}%22,%22InstanceType%22:%22${InstanceType}%22,%22MachineType%22:%22${ResizeMachineType}%22,%22ProjectId%22:%22${ProjectId}%22,%22Region%22:%22${Region}%22,%22SpecificationType%22:%22${SpecificationType}%22,%22StartAfterUpgrade%22:false,%22Zone%22:%22${Zone}%22%7D",
    "ScheduleTime": "${Eval(${GetTimestamp()}+300)}",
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
