package gormx

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"time"
)

type QueryFunc func(db *gorm.DB) *gorm.DB

func NewMysql(conf MysqlConf, plugin ...gorm.Plugin) *gorm.DB {
	if conf.DataSource == "" {
		panic("db source is empty")
	}

	var plugins = make(map[string]gorm.Plugin)
	for _, p := range plugin {
		plugins[p.Name()] = p
	}

	db, err := gorm.Open(mysql.Open(conf.DataSource), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix: conf.TablePrefix,
		},
		Logger: (&OrmLog{}).LogMode(logger.LogLevel(conf.LogLevel)),
		//Logger:  logger.Default.LogMode(logger.Info),
		Plugins: plugins,
	})
	if err != nil {
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	// SetMaxIdleConns 设置空闲连接池中连接的最大数量
	sqlDB.SetMaxIdleConns(conf.MaxIdle)

	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(conf.MaxOpen)

	// SetConnMaxLifetime 设置了连接可复用的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)
	return db
}
