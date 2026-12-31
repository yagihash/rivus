package main

import (
	"fmt"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// checkReceivedFields refuses an `empty_when_received` that names a field its type does not declare: it would do
// nothing without a word. Only the types of the program that was read can tell, so a type that it does not have, or
// says nothing of, is not judged.
func checkReceivedFields(prog *ir.Program, rules *model.Rules, names ruleNames) error {
	decls, canon := prog.Declarations(), prog.CanonType()
	for _, src := range rules.ParamTypes {
		for _, field := range src.EmptyWhenReceived {
			if typ, name, ok := decls.Undeclared(canon, ir.TypeID(src.Type), model.FieldNames(field)); ok {
				return fmt.Errorf("%s: E-value: empty_when_received %q: %s declares no field %s", names.of(src.EmptyAt), field, typ, name)
			}
		}
	}
	return nil
}
