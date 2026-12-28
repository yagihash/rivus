package model

import (
	"reflect"
	"testing"
)

// A copy says what the set says, and no list of it is the set's own: a list that is added to RuleSet and not to Clone fails.
func TestCloneSharesNoList(t *testing.T) {
	rs := &RuleSet{}
	v := reflect.ValueOf(rs).Elem()
	var lists []int
	for i := range v.NumField() {
		if f := v.Field(i); f.Kind() == reflect.Slice && f.CanSet() {
			f.Set(reflect.MakeSlice(f.Type(), 1, 1))
			lists = append(lists, i)
		}
	}
	if len(lists) < 10 {
		t.Fatalf("lists of a RuleSet: %d", len(lists))
	}
	got := rs.Clone()
	if !reflect.DeepEqual(got, rs) {
		t.Errorf("the copy differs: %+v", got)
	}
	for _, i := range lists {
		if reflect.ValueOf(got).Elem().Field(i).Pointer() == v.Field(i).Pointer() {
			t.Errorf("%s is shared", v.Type().Field(i).Name)
		}
	}
}
