package model

import "fmt"

// RefusalKind is why a row of flows, of calls, of a fact (runs, role) or a shared_fields is refused. The sentence of each kind is internal/modelfile's, which
// is where a user's rows are read: a new kind needs one there.
type RefusalKind int

// The kinds of a row of flows, of a row of calls, of a runs row, of a role row and of a shared_fields.
const (
	RefusedSecondAlias RefusalKind = iota + 1
	RefusedSource                  // Err says why `from` is no source
	RefusedDest                    // Err says why `to` is no destination
	RefusedAliasFromCell
	RefusedVarargKeys
	RefusedAliasFromReceiverPart
	RefusedShapeToField
	RefusedThrowKeys
	RefusedShapeOfPart
	RefusedSourceFieldKeys
	RefusedBareKeys
	RefusedErrorOperands // Value is what error_operands says
	RefusedErrorOperandsSource
	RefusedErrorOperandsWithoutPart
	RefusedSameShape
	RefusedSameShapeIfTarget
	RefusedIntoHeld
	RefusedThroughPointerAlone
	RefusedThroughPointerDest // Value is `to`
	RefusedKeepShapeToCell
	RefusedAliasDest
	RefusedAliasFromResult

	RefusedPosition // Value at Key is no position; Results says whether a result would be one there
	RefusedFnAndMethod
	RefusedMethodName // Value
	RefusedMethodRetOrMode
	RefusedMethodCell // Value
	RefusedRetCell    // Value
	RefusedCheckedBy  // Value
	RefusedCheckedByDiffers
	RefusedParams // Value
	RefusedMode   // Value
	RefusedRetWithoutFlow

	RefusedRunsKind            // Value is what runs says, as in the other kinds of a runs row up to RefusedRunsAt
	RefusedRunsTraitMethod     // Value
	RefusedRunsReceiverKeys    // Value
	RefusedRunsRustPositions   // Value
	RefusedRunsNeedsImpl       // Value
	RefusedRunsImplMethods     // Value
	RefusedRunsOperandsMethods // Value
	RefusedRunsFormat          // Value
	RefusedRunsNeedsMethods    // Value
	RefusedRunsAt              // Value is what at says
	RefusedRunsFormatPosition  // Value is what format says

	RefusedRole           // Value is what role says, as in the other kinds of a role row
	RefusedRoleNeedsArg   // Value
	RefusedRoleTakesNoArg // Value

	RefusedSharedFieldsFew
	RefusedSharedField // Value is the number

	// NumRefusalKinds is one more than the last kind.
	NumRefusalKinds
)

// RowKey is the key of a row that a refusal is about, by the name of package model.
type RowKey string

// The keys that a refusal can be about.
const (
	KeyFrom      RowKey = "from"
	KeyTo        RowKey = "to"
	KeyFn        RowKey = "fn"
	KeyMethod    RowKey = "method"
	KeyWith      RowKey = "with" // Refusal.Item says which
	KeyRet       RowKey = "ret"
	KeyCheckedBy RowKey = "checked_by"
	KeyParams    RowKey = "params"
	KeyMode      RowKey = "mode"
)

// Refusal is the error of the checks of a row (rowchecks.go), and of Build where it checks the same.
type Refusal struct {
	Kind RefusalKind
	// Row is, for a row of flows or calls, the name of the row as the caller of the check gave it (Build gives the function), List ("flows" or "calls") and Index the place
	// in it; for RefusedCheckedByDiffers, Value is what the first row says.
	Row   string
	List  string
	Index int
	Key   RowKey // empty: the refusal is of the whole item
	Item  int    // the place in `with`

	Value   string
	Results bool
	Err     error
}

// Error says the place and the kind, for a caller that has no sentence for it (the files rivus embeds).
func (r *Refusal) Error() string {
	place := ""
	if r.List != "" {
		place = fmt.Sprintf("%s.%s[%d]: ", r.Row, r.List, r.Index)
	}
	return fmt.Sprintf("%srefused: kind %d, key %q, value %q", place, r.Kind, r.Key, r.Value)
}

func (r *Refusal) Unwrap() error { return r.Err }
