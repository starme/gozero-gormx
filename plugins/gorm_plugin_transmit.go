package plugins

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"reflect"
)

type Transmit struct{}

func NewTransmit() *Transmit {
	return &Transmit{}
}

func (t *Transmit) Name() string {
	return "TransmitPlugin"
}

func (t *Transmit) Initialize(db *gorm.DB) error {
	_ = db.Callback().Create().Before("gorm:create").Register("transmit:before_create", beforeCreate)
	return nil
}

func beforeCreate(db *gorm.DB) {
	switch db.Statement.ReflectValue.Kind() {
	default:
		return
	case reflect.Slice, reflect.Array:
		for i := 0; i < db.Statement.ReflectValue.Len(); i++ {
			transmitMap := process(db.Statement.Context, db.Statement.Schema.Fields, db.Statement.ReflectValue.Index(i))
			if len(transmitMap) == 0 {
				continue
			}

			for _, relationship := range db.Statement.Schema.Relationships.Relations {
				relationField := db.Statement.Schema.LookUpField(relationship.Name)
				if relationField == nil {
					continue
				}

				val := relationField.ReflectValueOf(db.Statement.Context, db.Statement.ReflectValue.Index(i))
				transmit(db.Statement.Context, relationship.FieldSchema, val, transmitMap)
			}
		}
	case reflect.Struct:
		transmitMap := process(db.Statement.Context, db.Statement.Schema.Fields, db.Statement.ReflectValue)
		if len(transmitMap) == 0 {
			return
		}

		for _, relationship := range db.Statement.Schema.Relationships.Relations {
			relationField := db.Statement.Schema.LookUpField(relationship.Name)
			if relationField == nil {
				continue
			}

			val := relationField.ReflectValueOf(db.Statement.Context, db.Statement.ReflectValue)
			transmit(db.Statement.Context, relationship.FieldSchema, val, transmitMap)
		}
	}

}

func process(ctx context.Context, fields []*schema.Field, value reflect.Value) map[string]interface{} {
	var transmitMap = make(map[string]interface{})
	for _, f := range fields {
		if column, ok := f.TagSettings["TRANSMIT"]; ok {
			if fieldValue, isZero := f.ValueOf(ctx, value); !isZero {
				if _, ok = f.TagSettings["SERIALIZER"]; ok {
					transmitMap[column] = f.ReflectValueOf(ctx, value).Interface()
				} else {
					transmitMap[column] = fieldValue
				}
			}
		}
	}

	return transmitMap
}

func transmit(ctx context.Context, s *schema.Schema, value reflect.Value, transmitMap map[string]interface{}) {
	switch value.Kind() {
	default:
		return
	case reflect.Slice, reflect.Array:
		for i := 0; i < value.Len(); i++ {
			for _, field := range s.Fields {
				if _, ok := field.TagSettings["COLUMN"]; !ok {
					continue
				}

				if val, ok := transmitMap[field.TagSettings["COLUMN"]]; ok {
					field.Set(ctx, value.Index(i), val)
				}
			}
		}
	case reflect.Struct:
		for _, field := range s.Fields {
			if _, ok := field.TagSettings["COLUMN"]; !ok {
				continue
			}

			if val, ok := transmitMap[field.TagSettings["COLUMN"]]; ok {
				field.Set(ctx, value, val)
			}
		}
	}
}
