package main

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// Every field of ir.Program is merged over the languages or is listed as left out.
func TestMergeProgramKeepsEveryField(t *testing.T) {
	src, merged := &ir.Program{}, &ir.Program{}
	v := reflect.ValueOf(src).Elem()
	typ := v.Type()
	for i := range typ.NumField() {
		if _, out := notMerged[typ.Field(i).Name]; !out {
			setNonZero(t, typ.Field(i).Name, v.Field(i))
		}
	}
	mergeProgram(merged, src, true)
	got := reflect.ValueOf(merged).Elem()
	names := map[string]bool{}
	for i := range typ.NumField() {
		name := typ.Field(i).Name
		names[name] = true
		if _, out := notMerged[name]; !out && got.Field(i).IsZero() {
			t.Errorf("ir.Program.%s is lost by mergeProgram: merge it there or list it in notMerged", name)
		}
	}
	for name := range notMerged {
		if !names[name] {
			t.Errorf("notMerged lists %s, which ir.Program has not", name)
		}
	}
}

// setNonZero gives v a value that is not its zero.
func setNonZero(t *testing.T, name string, v reflect.Value) {
	t.Helper()
	switch v.Kind() {
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
	case reflect.Int:
		v.SetInt(1)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		setNonZero(t, name, v.Elem())
	case reflect.Struct:
		for i := range v.NumField() {
			setNonZero(t, name, v.Field(i))
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		v.SetMapIndex(reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem())
	default:
		t.Fatalf("ir.Program.%s: a %s is not filled by this test", name, v.Kind())
	}
}
