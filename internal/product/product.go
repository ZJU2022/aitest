package product

// Meta 描述各产品在 Nuwa 中的自动化特点。
type Meta struct {
	ID          string
	Label       string
	DataDir     string
	SamplerNote string // 实例内取样器说明
}

var All = []Meta{
	{ID: "mysql", Label: "UDB MySQL", DataDir: "data/mysql", SamplerNote: "实例内用 Type=sql（非 mysql），SSH Proxy + VirtualIP"},
	{ID: "pgsql", Label: "UDB PostgreSQL", DataDir: "data/pgsql", SamplerNote: "实例内用 Type=sql，字段同团队 pgsql 语料"},
	{ID: "sqlserver", Label: "UDB SQL Server", DataDir: "data/sqlserver", SamplerNote: "实例内用 Type=sql，见 1.md SQL Server 取样器"},
	{ID: "mongo", Label: "UDB MongoDB", DataDir: "data/mongo", SamplerNote: "用 mongo 取样器或 http，见 1.md MongoDB 取样器"},
	{ID: "proxy", Label: "UDB Proxy", DataDir: "data/proxy", SamplerNote: "以 http 调 UDBProxy API 为主"},
}

func ByID(id string) (Meta, bool) {
	for _, p := range All {
		if p.ID == id {
			return p, true
		}
	}
	return Meta{}, false
}
