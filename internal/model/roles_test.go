package model

import (
	"strings"
	"testing"
)

// A roles row names the part that a library function plays; a function with a role has no model.
func TestRoleRows(t *testing.T) {
	rs, err := parseSet(t, "ruleset: t@1\nroles:\n"+
		"  - {symbol: a#C.new, role: controller_new, sync_arg: sync, order_args: [onX]}\n"+
		"  - {symbol: a#C.add, role: controller_add}\n")
	if err != nil {
		t.Fatal(err)
	}
	r := Merge(rs)
	if row, ok := r.RoleOf("a#C.new"); !ok || row.Role != RoleControllerNew || row.SyncArg != "sync" || len(row.OrderArgs) != 1 {
		t.Errorf("RoleOf = %+v, %v", row, ok)
	}
	if r.IsRole("a#C.add", RoleControllerNew) || !r.IsRole("a#C.add", RoleControllerAdd) || r.IsRole("a#C.other", RoleControllerAdd) {
		t.Error("roles are not told apart")
	}
	if r.HasModel("a#C.add") {
		t.Error("a roles row made a model of the function")
	}
	var none *Rules
	if none.IsRole("a#C.add", RoleControllerAdd) {
		t.Error("no rules have roles")
	}
}

func TestRoleRowIsChecked(t *testing.T) {
	for _, c := range []struct{ name, row, want string }{
		{"unknown role", "{symbol: a#B.c, role: x}", "want controller_new"},
		{"new without sync_arg", "{symbol: a#B.c, role: controller_new}", "needs sync_arg"},
		{"add with sync_arg", "{symbol: a#B.c, role: controller_add, sync_arg: s}", "takes no sync_arg"},
		{"no symbol", "{role: controller_add}", "symbol is required"},
	} {
		_, err := parseSet(t, "ruleset: t@1\nroles:\n  - "+c.row+"\n")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
}

// A row written with /v* gives its role to the function of each major the program has; a row written for one major stands.
func TestRoleRowsExpandMajors(t *testing.T) {
	rs, err := parseSet(t, "ruleset: t@1\nroles:\n"+
		"  - {symbol: x.org/m/v*/pkg.Add, role: controller_add}\n"+
		"  - {symbol: x.org/m/v3/pkg.Add, role: stream_listen}\n")
	if err != nil {
		t.Fatal(err)
	}
	r := Merge(rs)
	r.ExpandMajors([]string{"x.org/m/v2/pkg", "x.org/m/v3/pkg"})
	if !r.IsRole("x.org/m/v2/pkg.Add", RoleControllerAdd) || !r.IsRole("x.org/m/v3/pkg.Add", RoleStreamListen) {
		t.Errorf("Roles = %+v", r.Roles)
	}
}
