package locale

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"reflect"
)

const (
	defaultLocaleTag  = "locale"
	defaultContextKey = "locale"
	defaultLocale     = "zh-CN"
)

// LocalePlugin 本地化插件
type LocalePlugin struct {
	ContextKey, LocaleTag string
}

// NewLocalePlugin 创建新的本地化插件
func NewLocalePlugin() *LocalePlugin {
	return &LocalePlugin{
		ContextKey: defaultContextKey,
		LocaleTag:  defaultLocaleTag,
	}
}

func (p *LocalePlugin) Name() string {
	return "locale_plugin"
}

func (p *LocalePlugin) Initialize(db *gorm.DB) error {
	db.Callback().Query().After("gorm:query").Register("locale:after_query", p.afterQuery)
	return nil
}

func (p *LocalePlugin) afterQuery(db *gorm.DB) {
	if db.Error != nil {
		return
	}

	if db.Statement.Schema == nil {
		return
	}

	var locale = db.Statement.Context.Value(p.ContextKey)
	if locale == nil {
		locale = defaultLocale
	}

	switch db.Statement.ReflectValue.Kind() {
	default:
		return
	case reflect.Slice, reflect.Array:
		for i := 0; i < db.Statement.ReflectValue.Len(); i++ {
			p.process(db, db.Statement.ReflectValue.Index(i), locale.(string))
		}
	case reflect.Struct:
		p.process(db, db.Statement.ReflectValue, locale.(string))
	}
}

func (p *LocalePlugin) process(db *gorm.DB, value reflect.Value, locale string) {
	if value.Kind() == reflect.Ptr {
		p.process(db, value.Elem(), locale)
		return
	}

	if value.Kind() != reflect.Struct {
		return
	}

	var replaceMap = make(map[string]interface{})
	for _, field := range db.Statement.Schema.Fields {
		if column, ok := field.TagSettings["LOCALE"]; ok {
			replaceMap[column] = p.ReplaceMap(db.Statement.Context, field, value, locale)
		}
	}

	for _, field := range db.Statement.Schema.Fields {
		if replaceMap[field.Name] != nil {
			field.Set(db.Statement.Context, value, replaceMap[field.Name])
		}
	}
}

func (p *LocalePlugin) ReplaceMap(ctx context.Context, field *schema.Field, value reflect.Value, locale string) interface{} {
	var fieldMap = make(map[string]interface{})

	if fieldValue, isZero := field.ValueOf(ctx, value); !isZero {
		if _, ok := field.TagSettings["SERIALIZER"]; ok {
			fieldMap = field.ReflectValueOf(ctx, value).Interface().(map[string]interface{})
		} else {
			fieldMap[locale] = fieldValue
		}
	}

	if v, ok := fieldMap[locale]; ok {
		return v
	}

	return ""
}
