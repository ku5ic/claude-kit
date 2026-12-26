package hooks

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// A saved stopRead of another shape would load with fields missing, so the
// version changes with the shape. When this fails, bump stopReadVersion and
// paste the shape it prints.
func TestStopReadVersionNamesItsShape(t *testing.T) {
	t.Parallel()
	const want = `6: {version int, path string, offset int64, line int, turn_offset int64, turn_line int` +
		`, walk {last_edit int, last_review int, started map[string]int, running map[string]bool, ticked []string, review_arrived int, arrived_at string, review_reported int` +
		`, report_writes map[string]{line int, path string}, cited []string, code_edits map[string]bool, edit_prev map[string]int` +
		`, hold_from int, answered int, asks map[string]bool, fixes map[string]bool, fix_turn bool, held bool}}`
	if got := fmt.Sprintf("%d: %s", stopReadVersion, shape(reflect.TypeFor[stopRead]())); got != want {
		t.Errorf("stopRead's shape changed; got\n%s\nwant\n%s", got, want)
	}
}

// shape is typ as JSON saves it: each field's JSON name and shape, in order.
func shape(typ reflect.Type) string {
	switch typ.Kind() {
	case reflect.Pointer:
		return shape(typ.Elem())
	case reflect.Slice:
		return "[]" + shape(typ.Elem())
	case reflect.Map:
		return "map[" + shape(typ.Key()) + "]" + shape(typ.Elem())
	case reflect.Struct:
		var fields []string
		for f := range typ.Fields() {
			if f.IsExported() {
				fields = append(fields, f.Tag.Get("json")+" "+shape(f.Type))
			}
		}
		return "{" + strings.Join(fields, ", ") + "}"
	default:
		return typ.String()
	}
}
