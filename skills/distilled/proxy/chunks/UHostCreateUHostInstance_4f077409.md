# HTTP: UHost|CreateUHostInstance

产品: proxy | 场景: udbproxy综合测试-5月 (proxy/proxy/data (8).json)

```json
{
  "ApiName": "CreateUHostInstance",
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
      "Expected": "CreateUHostInstanceResponse",
      "Expression": "Action",
      "Operator": "eq"
    }
  ],
  "Banned": false,
  "Body": "",
  "CreatedAt": 1778049704,
  "DelayTime": 0,
  "Dependency": [
    "4"
  ],
  "Domain": "${Url}",
  "Extractor": [
    {
      "Expression": "UHostIds.0",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "UHostId_1"
    },
    {
      "Expression": "IPs.0",
      "ExtractorProperty": 0,
      "ExtractorTargetType": 1,
      "ExtractorType": 1,
      "TargetVariableName": "PrivateIP_1"
    }
  ],
  "FormPayload": {},
  "Headers": {
    "Content-Type": "application/json"
  },
  "IntervalTime": 0,
  "IsPublicGateway": true,
  "Method": "POST",
  "Name": "云主机uhost ",
  "Parameters": {},
  "Payload": {
    "Action": "CreateUHostInstance",
    "AutoDataDiskInit": "On",
    "CPU": "${CPU}",
    "ChargeType": "${ChargeType}",
    "Disks.0.BackupType": "NONE",
    "Disks.0.Encrypted": false,
    "Disks.0.IsBoot": "True",
    "Disks.0.Size": "${Sysd_Size}",
    "Disks.0.Type": "${Sysd_Type}",
    "Disks.1.BackupType": "NONE",
    "Disks.1.Encrypted": false,
    "Disks.1.IsBoot": "False",
    "Disks.1.Size": "${DBd_Size}",
    "Disks.1.Type": "${DBd_Type}",
    "Features.UNI": false,
    "HostBinding": false,
    "HotplugFeature": false,
    "HpcEnhanced": false,
    "ImageId": "uimage-1q2v9of1w4hk",
    "LoginMode": "Password",
    "MachineType": "${UhostMachineType}",
    "MaxCount": "${UH_MaxCount}",
    "Memory": "${Memory}",
    "MinCount": "${UH_MinCount}",
    "MinimalCpuPlatform": "Intel/Auto",
    "Name": "UMongoDBReplicaSet-Autotest",
    "NetworkInterface.0.EIP.Bandwidth": "1",
    "NetworkInterface.0.EIP.CouponId": "",
    "NetworkInterface.0.EIP.OperatorName": "${UH_EIPType}",
    "NetworkInterface.0.EIP.PayMode": "Bandwidth",
    "Password": "${Base64Encode(${Passwd})}",
    "ProjectId": "${ProjectId}",
    "Quantity": 1,
    "Region": "${Region}",
    "SecurityMode": "Firewall",
    "SubnetId": "${SubnetId}",
    "VPCId": "${VPCId}",
    "Zone": "${Zone}"
  },
  "Product": "UHost",
  "Recycle": false,
  "RetryTime": 0,
  "Tag": [
    "copy"
  ],
  "TargetPort": "",
  "Timeout": 60,
  "Type": "http"
}
```
