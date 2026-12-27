// Package dep is read as a dependency (-dep-dir). Its bodies return b and lose a; the rows of rows.yaml say the
// opposite, so a finding tells which of the two was used.
package dep

func Direct(a, b string) string { return b }

type T struct{}

func (T) Method(a, b string) string { return b }

func First(a, b string) string { return b }

func Second(a, b string) string { return b }

type Doc struct{ s string }

func Parse(s string) *Doc { return &Doc{s: s} }

func (d *Doc) Text() string { return d.s }
