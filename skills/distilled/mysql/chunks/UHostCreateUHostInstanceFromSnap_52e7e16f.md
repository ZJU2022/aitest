# HTTP: UHost|CreateUHostInstanceFromSnapshot

产品: mysql | 场景: lfwtest-临时测试 (mysql/mysql/data (12).json)

```json
{
  "ApiName": "CreateUHostInstanceFromSnapshot",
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
      "Expected": "CreateUHostInstanceFromSnapshotResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "DelayTime": 0,
  "Domain": "${InnerUrl}",
  "Extractor": [],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "CreateUDBInstance",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUHostInstanceFromSnapshot",
    "CPU": 0,
    "ChargeType": "",
    "CouponId": "${CouponId}",
    "DiskSnapshotId": "${DiskSnapshotId}",
    "HotplugFeature": false,
    "KeyPair": "${KeyPair}",
    "LoginMode": "",
    "Memory": 0,
    "Name": "",
    "NetCapability": "",
    "NetworkId": "",
    "Password": "",
    "PrivateIp.0": "",
    "ProjectId": "${ProjectId}",
    "Quantity": 0,
    "Region": "${Region}",
    "SecurityGroupId": "",
    "StorageType": "",
    "SystemSnapshotId": "",
    "TimemachineFeature": "",
    "UHostId": "",
    "UHostType": "",
    "Zone": "${Zone}"
  },
  "Product": "UHost",
  "Recycle": false,
  "RetryTime": 0,
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
