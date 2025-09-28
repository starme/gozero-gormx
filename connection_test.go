package gormx

import (
	"fmt"
	"testing"
)

// 由于 user.AuthUser 未定义，这里用一个简单的结构体代替
type AuthUser struct {
	ID   int
	Name string
}

func TestPlugin(t *testing.T) {
	db := NewMysql(MysqlConf{
		DataSource: "root:zhangjian@tcp(127.0.0.1:3306)/talent_stocktake?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai",
	})

	var u []AuthUser
	db.Model(&AuthUser{}).Where("id = ?", 2).Find(&u)
	fmt.Println(u)
}
