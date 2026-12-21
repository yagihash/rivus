// Package dep stands for libraries that call a method of an object they are given: the accept of a visitor, a
// validator that asks a value for what to validate, a client that runs a hook. The bodies say nothing of the calls:
// rules.yaml of the case does. The package is not among the loaded patterns, so it is a dependency.
package dep

// Visitor has one method for each kind of node.
type Visitor interface {
	VisitLit(n *LitImpl)
	VisitNum(n *Num)
}

// Node is visited by Accept, which calls the method of the visitor named after the type, without the Impl suffix.
type Node interface {
	Accept(v Visitor)
}

// LitImpl is visited by VisitLit.
type LitImpl struct{ Value string }

// Accept calls VisitLit.
func (n *LitImpl) Accept(v Visitor) {}

// Num is visited by VisitNum: its name has no suffix.
type Num struct{ Value string }

// Accept calls VisitNum.
func (n *Num) Accept(v Visitor) {}

// ExtImpl is a node that Visitor has no method for.
type ExtImpl struct{ Value string }

// Accept calls VisitExt when the visitor has it.
func (n *ExtImpl) Accept(v Visitor) {}

// ShapeVisitor names its methods after the whole type name.
type ShapeVisitor interface {
	VisitCircleImpl(s *CircleImpl)
}

// CircleImpl is visited by VisitCircleImpl.
type CircleImpl struct{ Value string }

// Accept calls VisitCircleImpl.
func (s *CircleImpl) Accept(v ShapeVisitor) {}

// Validate calls ValidatorValue of v, when v has one.
func Validate(v any) {}

// Hook is run for each command.
type Hook interface {
	ProcessHook(cmd string)
}

// Client runs its hooks.
type Client struct{}

// AddHook keeps the hook and runs it for the commands that follow.
func (c *Client) AddHook(h Hook) {}
