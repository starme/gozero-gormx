package plugins

import (
	"gorm.io/gorm/clause"
	"talent-review/app/model/template"
	"talent-review/pkg/gormx"
	"testing"
)

var res = []*template.Template{
	{
		BaseTemplate: template.BaseTemplate{
			Code: "MB005",
		},
		LocaleName: map[string]any{"zh-CN": "测试模板"},
		LocaleDesc: map[string]any{"zh-CN": "测试模板描述"},
		Modules: []*template.TemplateModule{
			{
				BaseTemplateModule: template.BaseTemplateModule{
					Code: "MK00501",
					Sort: 1,
				},
				LocaleName: map[string]any{"zh-CN": "测试模块"},
				LocaleDesc: map[string]any{"zh-CN": "测试模块描述"},
				Components: []*template.TemplateComponent{
					{
						BaseTemplateComponent: template.BaseTemplateComponent{
							Code:    "MK0050101",
							Sort:    1,
							Setting: "{}",
						},
						LocaleName: map[string]any{"zh-CN": "测试组件1"},
						LocaleDesc: map[string]any{"zh-CN": "测试组件描述1"},
						Fields: []*template.TemplateField{
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK010101",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段1"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述1"},
							},
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK010102",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段2"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述2"},
							},
						},
					},
					{
						BaseTemplateComponent: template.BaseTemplateComponent{
							Code:    "MK0050102",
							Sort:    2,
							Setting: "{}",
						},
						LocaleName: map[string]any{"zh-CN": "测试组件2"},
						LocaleDesc: map[string]any{"zh-CN": "测试组件描述2"},
						Fields: []*template.TemplateField{
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK010201",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段3"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述3"},
							},
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK010202",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段4"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述4"},
							},
						},
					},
				},
			},
			{
				BaseTemplateModule: template.BaseTemplateModule{
					Code: "MK00502",
					Sort: 2,
				},
				LocaleName: map[string]any{"zh-CN": "测试模块2"},
				LocaleDesc: map[string]any{"zh-CN": "测试模块描述2"},
				Components: []*template.TemplateComponent{
					{
						BaseTemplateComponent: template.BaseTemplateComponent{
							Code:    "MK0050201",
							Sort:    1,
							Setting: "{}",
						},
						LocaleName: map[string]any{"zh-CN": "测试组件3"},
						LocaleDesc: map[string]any{"zh-CN": "测试组件描述3"},
						Fields: []*template.TemplateField{
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK020101",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段5"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述5"},
							},
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK020102",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段6"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述6"},
							},
						},
					},
					{
						BaseTemplateComponent: template.BaseTemplateComponent{
							Code:    "MK0050202",
							Sort:    2,
							Setting: "{}",
						},
						LocaleName: map[string]any{"zh-CN": "测试组件4"},
						LocaleDesc: map[string]any{"zh-CN": "测试组件描述4"},
						Fields: []*template.TemplateField{
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK020201",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段7"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述7"},
							},
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK020202",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段8"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述8"},
							},
						},
					},
				},
			},
		},
	},
	{
		BaseTemplate: template.BaseTemplate{
			Code: "MB006",
		},
		LocaleName: map[string]any{"zh-CN": "测试模板2"},
		LocaleDesc: map[string]any{"zh-CN": "测试模板描述2"},
		Modules: []*template.TemplateModule{
			{
				BaseTemplateModule: template.BaseTemplateModule{
					Code: "MK00601",
					Sort: 1,
				},
				LocaleName: map[string]any{"zh-CN": "测试模块"},
				LocaleDesc: map[string]any{"zh-CN": "测试模块描述"},
				Components: []*template.TemplateComponent{
					{
						BaseTemplateComponent: template.BaseTemplateComponent{
							Code:    "MK0060101",
							Sort:    1,
							Setting: "{}",
						},
						LocaleName: map[string]any{"zh-CN": "测试组件1"},
						LocaleDesc: map[string]any{"zh-CN": "测试组件描述1"},
						Fields: []*template.TemplateField{
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK010101",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段1"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述1"},
							},
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK010102",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段2"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述2"},
							},
						},
					},
					{
						BaseTemplateComponent: template.BaseTemplateComponent{
							Code:    "MK0060102",
							Sort:    2,
							Setting: "{}",
						},
						LocaleName: map[string]any{"zh-CN": "测试组件2"},
						LocaleDesc: map[string]any{"zh-CN": "测试组件描述2"},
						Fields: []*template.TemplateField{
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK010201",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段3"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述3"},
							},
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK010202",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段4"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述4"},
							},
						},
					},
				},
			},
			{
				BaseTemplateModule: template.BaseTemplateModule{
					Code: "MK00602",
					Sort: 2,
				},
				LocaleName: map[string]any{"zh-CN": "测试模块2"},
				LocaleDesc: map[string]any{"zh-CN": "测试模块描述2"},
				Components: []*template.TemplateComponent{
					{
						BaseTemplateComponent: template.BaseTemplateComponent{
							Code:    "MK0060201",
							Sort:    1,
							Setting: "{}",
						},
						LocaleName: map[string]any{"zh-CN": "测试组件3"},
						LocaleDesc: map[string]any{"zh-CN": "测试组件描述3"},
						Fields: []*template.TemplateField{
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK020101",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段5"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述5"},
							},
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK020102",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段6"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述6"},
							},
						},
					},
					{
						BaseTemplateComponent: template.BaseTemplateComponent{
							Code:    "MK0060202",
							Sort:    2,
							Setting: "{}",
						},
						LocaleName: map[string]any{"zh-CN": "测试组件4"},
						LocaleDesc: map[string]any{"zh-CN": "测试组件描述4"},
						Fields: []*template.TemplateField{
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK020201",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段7"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述7"},
							},
							{
								BaseTemplateField: template.BaseTemplateField{
									Code:  "MK020202",
									Type:  10,
									Extra: "{}",
								},
								LocaleName: map[string]any{"zh-CN": "测试字段8"},
								LocaleDesc: map[string]any{"zh-CN": "测试字段描述8"},
							},
						},
					},
				},
			},
		},
	},
}

func TestBeforeCreate(t *testing.T) {
	db := gormx.NewMysql(gormx.MysqlConf{
		DataSource: "root:zhangjian@tcp(127.0.0.1:3306)/talent_stocktake?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai",
	})

	db.Use(NewTransmit())

	db.Clauses(clause.OnConflict{DoNothing: true}).Create(&res)
}
