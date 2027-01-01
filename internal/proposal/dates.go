package proposal

import (
	"reflect"
	"strings"
	"time"
)

// dateFields are the JSON names of the proposal fields that hold a date.
var dateFields = map[string]bool{
	"created_at": true, "settled_at": true, "decided_at": true, "date": true,
	"last_reviewed_at": true, "reviewed_at": true, "review_after": true,
}

// checkDates refuses a date that is not a calendar day in YYYY-MM-DD form,
// at any depth of the proposal; an empty one is left to defaults. A signature dated
// after today was not given yet.
func checkDates(p Proposal, today string) error {
	return walkDates(reflect.ValueOf(p), today)
}

func walkDates(v reflect.Value, today string) error {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			return walkDates(v.Elem(), today)
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if err := walkDates(v.Index(i), today); err != nil {
				return err
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			field := v.Type().Field(i)
			if !field.IsExported() {
				continue
			}
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if value := v.Field(i); dateFields[name] && value.Kind() == reflect.String {
				if s := value.String(); s != "" {
					if _, err := time.Parse("2006-01-02", s); err != nil {
						return validationError("'%s' %q is not a calendar date in YYYY-MM-DD form.", name, s)
					}
					if name == "date" && s > today {
						return validationError("'date' %s: a decision of that day has not been made by %s.", s, today)
					}
				}
			} else if err := walkDates(value, today); err != nil {
				return err
			}
		}
	}
	return nil
}
