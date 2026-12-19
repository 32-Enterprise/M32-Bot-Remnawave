package coretest

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Fingerprint это всё состояние хранилища одной строкой, кроме журнала действий, отметок уведомлений
// и тревог админам: отказ в праве пишет только их. Тест прав сверяет отпечатки до отказа и после.
func (s *Store) Fingerprint() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := *s.st
	st.audit, st.notices, st.reqs, st.nextID = nil, nil, nil, 0
	st.tasks = slices.DeleteFunc(slices.Clone(st.tasks), func(r taskRow) bool {
		return r.Kind == core.KindNotifyAdmin || r.Kind == core.KindNotifyOwner
	})
	var b strings.Builder
	dump(&b, reflect.ValueOf(st))
	return b.String()
}

var timeType = reflect.TypeOf(time.Time{})

// dump пишет значение вместе с неэкспортированными полями: указатели раскрываются (копия состояния в транзакции
// даёт новые адреса), ключи карт сортируются, время без пояса.
func dump(b *strings.Builder, v reflect.Value) {
	if v.Type() == timeType {
		fmt.Fprintf(b, "t%d.%d", v.Field(0).Uint(), v.Field(1).Int())
		return
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		dump(b, v.Elem())
	case reflect.Struct:
		b.WriteString("{")
		for i := range v.NumField() {
			b.WriteString(v.Type().Field(i).Name + ":")
			dump(b, v.Field(i))
			b.WriteString(" ")
		}
		b.WriteString("}")
	case reflect.Map:
		var rows []string
		for it := v.MapRange(); it.Next(); {
			var kv strings.Builder
			dump(&kv, it.Key())
			kv.WriteString("=")
			dump(&kv, it.Value())
			rows = append(rows, kv.String())
		}
		slices.Sort(rows)
		b.WriteString("map[" + strings.Join(rows, " ") + "]")
	case reflect.Slice, reflect.Array:
		b.WriteString("[")
		for i := range v.Len() {
			dump(b, v.Index(i))
			b.WriteString(" ")
		}
		b.WriteString("]")
	case reflect.Bool:
		fmt.Fprint(b, v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		fmt.Fprint(b, v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		fmt.Fprint(b, v.Uint())
	case reflect.Float32, reflect.Float64:
		fmt.Fprint(b, v.Float())
	case reflect.String:
		fmt.Fprintf(b, "%q", v.String())
	default:
		b.WriteString(v.Kind().String())
	}
}
