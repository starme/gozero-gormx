package locale

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"talent-review/app/model/column"
	"talent-review/pkg/gormx"
	"testing"
	"time"
)

type (
	BaseIndex struct {
		Id          uint64         `db:"id" gorm:"column:id"`
		Code        string         `db:"code" gorm:"column:code"`               // 编码
		Type        int64          `db:"type" gorm:"column:type"`               // 类型
		Alias       string         `db:"alias" gorm:"column:alias"`             // 名称
		Name        string         `db:"name" gorm:"column:name"`               // 显示名称
		Description string         `db:"description" gorm:"column:description"` // 说明
		Dimension   string         `db:"dimension" gorm:"column:dimension"`     // 维度
		Extra       string         `db:"extra" gorm:"column:extra"`             // 额外配置
		CreatedAt   time.Time      `db:"created_at" gorm:"column:created_at"`   // 创建时间
		UpdatedAt   time.Time      `db:"updated_at" gorm:"column:updated_at"`   // 更新时间
		DeletedAt   gorm.DeletedAt `db:"deleted_at" gorm:"column:deleted_at"`   // 删除时间
	}

	Index struct {
		BaseIndex
		LocaleName map[string]any `gorm:"column:name;serializer:json;locale:Name"`               // 名称
		LocaleDesc map[string]any `gorm:"column:description;serializer:json;locale:Description"` // 描述
		Dimension  []string       `gorm:"column:dimension;serializer:json"`
	}
)

func (Index) TableName() string {
	return "`column`"
}

func TestLocalAfterQuery(t *testing.T) {
	db := gormx.NewMysql(gormx.MysqlConf{
		DataSource: "root:zhangjian@tcp(127.0.0.1:3306)/talent_stocktake?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai",
	})

	db.Use(NewLocalePlugin())

	var res column.Column
	//var res Index

	ctx := context.Background()
	//ctx = context.WithValue(ctx, "locale", "zh-CN")

	db.WithContext(ctx).Where("code = ?", "XX0013").First(&res)

	fmt.Printf("%+v\n", res)
}
