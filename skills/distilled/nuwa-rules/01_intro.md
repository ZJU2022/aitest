# nuwa-intro

我们需要根据AI技术，比如agent，RAG，skill，提示词调优等来完成一个测试提效方案

我是ucloud大数据产品线下测试开发，负责mysql，pgsql，sqlserer等产品的测试、

我们通过nuwa这个测试平台来完成测试用例管理，业务测试流程管理，自动化开发与运行，定时自动化等
所以我在想我们能通过什么来提升效率？

下面我贴下nuwa的文档

接口文档
服务	文档地址
nuwa-api
自动化	生产环境 https://nuwa-api.ucloudadmin.com/nuwa-api/docs/index.html
测试环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-api/docs/index.html
开发环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-api/docs/index.html
nuwa-manager
测试管理	生产环境 https://nuwa-api.ucloudadmin.com/nuwa-manager/docs/index.html
测试环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager/docs/index.html
开发环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager/docs/index.html
环境地址(CAS鉴权)
生产环境
自动化服务 https://nuwa-api.ucloudadmin.com/nuwa-api
测试流程管理服务 https://nuwa-api.ucloudadmin.com/nuwa-manager
测试流程管理服务上传 https://nuwa-api.ucloudadmin.com/nuwa-manager/upload
测试流程管理服务下载 https://nuwa-api.ucloudadmin.com/nuwa-manager/download
测试环境
自动化服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-api
测试流程管理服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager
测试流程管理服务上传 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager/upload
测试流程管理服务下载 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager/download
开发环境
自动化服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-api
测试流程管理服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager
测试流程管理服务上传 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager/upload
测试流程管理服务下载 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager/download
OpenAPI 地址
注意
正式环境
需要鉴权，请求Header中设置 auth-key = $your-auth-key
Auth-key 获取方式：https://sre-gw.ucloudadmin.com/mg/v1/mg/get_token/
测试/开发环境
请求Header中设置 remote_user = $your-english-name
生产环境
自动化服务 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-api/
测试流程管理服务 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-manager/
测试流程管理服务上传 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-manager/upload
测试流程管理服务下载 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-manager/download
测试环境
自动化服务 http://10.72.164.133:8001/nuwa-api/
测试流程管理服务 http://10.72.164.133:8001/nuwa-manager/
测试流程管理服务上传 http://10.72.164.133:8001/nuwa-manager/upload
测试流程管理服务下载 http://10.72.164.133:8001/nuwa-manager/download
开发环境
自动化服务 http://10.72.164.133:8001/nuwa-dev/nuwa-api/
测试流程管理服务 http://10.72.164.133:8001/nuwa-dev/nuwa-manager/
测试流程管理服务上传 http://10.72.164.133:8001/nuwa-dev/nuwa-manager/upload
测试流程管理服务下载 http://10.72.164.133:8001/nuwa-dev/nuwa-manager/download
