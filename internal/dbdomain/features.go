package dbdomain

// Feature 是数据库产品线测试维度（不是 Nuwa 能力维度）。
type Feature struct {
	ID       string
	Name     string
	Keywords []string
	APIs     []string
}

// Features 与团队 MySQL 自动化语料对齐的能力清单。
var Features = []Feature{
	{ID: "backup", Name: "备份/恢复", Keywords: []string{"备份", "Backup", "Binlog"}, APIs: []string{"BackupUDBInstance", "BackupUDBInstanceBinlog", "DescribeUDBBackup", "DeleteUDBBackup"}},
	{ID: "log", Name: "日志/日志包", Keywords: []string{"日志", "Log", "SlowLog", "ErrorLog"}, APIs: []string{"BackupUDBInstanceSlowLog", "BackupUDBInstanceErrorLog", "DescribeUDBLogPackage", "DeleteUDBLogPackage"}},
	{ID: "ssl", Name: "SSL", Keywords: []string{"SSL", "Ssl"}, APIs: []string{}},
	{ID: "resize", Name: "升降级/规格/磁盘", Keywords: []string{"升降级", "规格", "Resize", "磁盘", "Upgrade"}, APIs: []string{"CheckUDBResizeInBatch", "ResizeUDBInstance"}},
	{ID: "slave", Name: "从库/HA", Keywords: []string{"从库", "Slave", "HA", "高可用"}, APIs: []string{"CreateUDBSlave", "slaveDBIds"}},
	{ID: "proxy", Name: "数据库代理", Keywords: []string{"代理", "Proxy", "udbproxy"}, APIs: []string{"ListUDBProxyInstanceByDB", "StopUDBProxy", "DeleteUDBProxy"}},
	{ID: "cleanup", Name: "资源回收", Keywords: []string{"回收", "autotest", "清理"}, APIs: []string{"StopUDBInstance", "DeleteUDBInstance"}},
	{ID: "billing", Name: "计费项", Keywords: []string{"计费"}, APIs: []string{"GetResourceConfigInfo"}},
	{ID: "params", Name: "参数模板", Keywords: []string{"参数", "ParamTemplate"}, APIs: []string{"ListUDBParamTemplate"}},
	{ID: "schedule", Name: "定时任务", Keywords: []string{"定时", "Schedule"}, APIs: []string{"AddUDBScheduleTask"}},
	{ID: "sql_crud", Name: "实例内 SQL 校验", Keywords: []string{"CRUD", "crud"}, APIs: []string{}},
	{ID: "cross_zone", Name: "跨可用区", Keywords: []string{"跨可用区"}, APIs: []string{}},
	{ID: "create", Name: "实例创建链路", Keywords: []string{"新机型", "创建实例", "CreateUDB"}, APIs: []string{"CreateUDBInstance", "ListUDBParamTemplate"}},
}

// SQLRecipe 是可粘贴到 Nuwa「sql 取样器」的 CmdList 模板。
type SQLRecipe struct {
	ID          string
	Name        string
	WhenToUse   string
	CmdList     []string
	NeedVars    []string
}

var SQLRecipes = []SQLRecipe{
	{
		ID: "version", Name: "版本号",
		WhenToUse: "创建或升级后确认 MySQL 版本",
		CmdList:   []string{"select version() as v"},
		NeedVars:  []string{"VirtualIP", "AdminUser", "AdminPassword", "UhostEIP", "Username", "Passwd"},
	},
	{
		ID: "crud_db", Name: "库表 CRUD",
		WhenToUse: "确认实例可读写",
		CmdList: []string{
			"create database if not exists autotest_db",
			"create table if not exists autotest_db.t1(id int primary key, name varchar(32))",
			"insert into autotest_db.t1 values(1,'a')",
			"select count(*) from autotest_db.t1",
		},
		NeedVars: []string{"VirtualIP", "AdminUser", "AdminPassword", "UhostEIP", "Username", "Passwd"},
	},
	{
		ID: "user_priv", Name: "业务账号",
		WhenToUse: "检查业务用户是否可连接（需先在变量组配置业务账号）",
		CmdList:   []string{"select user, host from mysql.user where user not in ('root','mysql.sys','mysql.session','mysql.infoschema') limit 20"},
		NeedVars:  []string{"VirtualIP", "AdminUser", "AdminPassword"},
	},
	{
		ID: "readonly", Name: "只读实例（若有只读地址）",
		WhenToUse: "HA/只读场景下对只读端做查询",
		CmdList:   []string{"select @@read_only as ro"},
		NeedVars:  []string{"VirtualIP", "AdminUser", "AdminPassword"},
	},
}
