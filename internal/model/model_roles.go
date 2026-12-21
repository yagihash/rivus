package model

import (
	"fmt"
	"slices"
)

// The values of RoleRow.Role: what a library function is for the analyses that follow a Dart StreamController (internal/taint
// synclisten.go). The analysis (which controller, which listen reaches which add, which field holds it) is code; which
// function plays which part is knowledge, and it is here.
const (
	// RoleControllerNew says the call makes a StreamController. SyncArg names the argument that makes it call its listeners in
	// add; OrderArgs name the callbacks that change the order of the calls (a controller that is given one is not read).
	RoleControllerNew = "controller_new"
	// RoleControllerAdd says the call adds an event to the controller that is its receiver.
	RoleControllerAdd = "controller_add"
	// RoleStreamListen says the call registers the callback that is its first argument and gives the subscription.
	RoleStreamListen = "stream_listen"
	// RoleSubscriptionPause says the call stops the subscription that is its receiver from calling its callback.
	RoleSubscriptionPause = "subscription_pause"
	// RoleSubscriptionReplace says the call replaces the callback of the subscription that is its receiver.
	RoleSubscriptionReplace = "subscription_replace"
)

// RoleRow says which part of a family of functions a library function plays (a RoleXxx). It is a row of its own, not a field of
// a propagator: a role is read by one analysis that follows the family, and gives the function no model.
type RoleRow struct {
	Provenance `yaml:",inline"`
	Symbol     string `yaml:"symbol"`
	Role       string `yaml:"role"`
	// SyncArg and OrderArgs are the names of the named arguments of a controller_new row.
	SyncArg   string   `yaml:"sync_arg"`
	OrderArgs []string `yaml:"order_args"`
}

func validateRole(c RoleRow, what string) error {
	switch c.Role {
	case RoleControllerNew:
		if c.SyncArg == "" {
			return fmt.Errorf("%s: role: %s needs sync_arg", what, c.Role)
		}
		return nil
	case RoleControllerAdd, RoleStreamListen, RoleSubscriptionPause, RoleSubscriptionReplace:
		if c.SyncArg != "" || len(c.OrderArgs) > 0 {
			return fmt.Errorf("%s: role: %s takes no sync_arg or order_args", what, c.Role)
		}
		return nil
	}
	return fmt.Errorf("%s: role is %q (want %s, %s, %s, %s or %s)", what, c.Role, RoleControllerNew, RoleControllerAdd,
		RoleStreamListen, RoleSubscriptionPause, RoleSubscriptionReplace)
}

// RoleOf is the row of the role that the library function plays, if it plays one (nil rules: none).
func (r *Rules) RoleOf(symbol string) (RoleRow, bool) {
	if r == nil {
		return RoleRow{}, false
	}
	row, ok := r.Roles[symbol]
	return row, ok
}

// IsRole reports whether the function plays the role.
func (r *Rules) IsRole(symbol, role string) bool {
	row, ok := r.RoleOf(symbol)
	return ok && row.Role == role
}

func (r *Rules) addRoles(rows []RoleRow) {
	for _, c := range rows {
		c.OrderArgs = slices.Clone(c.OrderArgs)
		r.Roles[c.Symbol] = c
	}
}

func canonRoles(m map[string]RoleRow, canon func(string) string) map[string]RoleRow {
	out := make(map[string]RoleRow, len(m))
	for k, v := range m {
		to := canon(k)
		v.Symbol = to
		out[to] = v
	}
	return out
}

// ControllerNew is the row of a function that makes a StreamController.
func (r *Rules) ControllerNew(symbol string) (RoleRow, bool) {
	row, ok := r.RoleOf(symbol)
	return row, ok && row.Role == RoleControllerNew
}
