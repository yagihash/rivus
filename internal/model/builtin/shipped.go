package builtin

import (
	"sync"
	"sync/atomic"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// The rule sets of the shipped layering do not depend on the run, so each is made once in a process, when it is first
// asked for: a set that no run uses is never made.
var (
	ruleSets  sync.Map // by setKey: func() (*model.RuleSet, error)
	assembled atomic.Int64
)

type setKey struct {
	scope Scope
	name  string
}

// RuleSet is the rule set of the shipped file of that name. Every call returns a copy (model.RuleSet.Clone), so the caller
// may change it.
func RuleSet(name string) (*model.RuleSet, error) { return All.RuleSet(name) }

// RuleSet is the function RuleSet, read with the files of the scope alone, which the file has to be one of.
func (s Scope) RuleSet(name string) (*model.RuleSet, error) {
	key := setKey{s, name}
	once, ok := ruleSets.Load(key)
	if !ok {
		once, _ = ruleSets.LoadOrStore(key, sync.OnceValues(func() (*model.RuleSet, error) {
			assembled.Add(1)
			y, err := shipped(s)
			if err != nil {
				return nil, err
			}
			return y.RuleSet(name)
		}))
	}
	rs, err := once.(func() (*model.RuleSet, error))()
	if err != nil {
		return nil, err
	}
	return rs.Clone(), nil
}

// Assembled is how many shipped rule sets this process has made: for the tests that no run makes one a second time.
func Assembled() int { return int(assembled.Load()) }

// Header is modelfile.Layered.Header of the shipped file of that name.
func Header(name string) (header *model.RuleSet, ok bool, err error) { return All.Header(name) }

// Header is the function Header, read as Scope.RuleSet reads.
func (s Scope) Header(name string) (header *model.RuleSet, ok bool, err error) {
	y, err := shipped(s)
	if err != nil {
		return nil, false, err
	}
	header, ok = y.l.Header(modelfile.FileID{Name: name, Bundled: true})
	return header, ok, nil
}
