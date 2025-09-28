package gormx

type MysqlConf struct {
	DataSource  string
	TablePrefix string `json:",optional"`
	MaxIdle     int    `json:",default=10"`
	MaxOpen     int    `json:",default=100"`
	LogLevel    int    `json:",default=4"`
}
