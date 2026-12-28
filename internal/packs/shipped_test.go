package packs

import (
	"reflect"
	"sync"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
)

// A shipped pack is chosen by what its file says of itself, without its rows: that has to be what its rules say.
func TestShippedProfileIsThatOfTheRules(t *testing.T) {
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	headers := 0
	for _, p := range all {
		rs, err := p.RuleSet()
		if err != nil {
			t.Fatalf("%s: %v", p.Ref(), err)
		}
		if got, want := p.profile, profileOf(rs); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: profile %+v, want %+v", p.Ref(), got, want)
		}
		if _, ok, err := builtin.Header(p.File()); err != nil {
			t.Fatal(err)
		} else if ok {
			headers++
		}
	}
	if headers == 0 || headers == len(all) {
		t.Errorf("%d of %d packs are read by their header: both ways are meant to be in use", headers, len(all))
	}
}

// The packs are read and their rules made once; runs side by side share them, and what one does with its sets is not seen
// by another.
func TestShippedPacksAreSharedAndNotChanged(t *testing.T) {
	first, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			all, err := Load()
			if err != nil {
				t.Error(err)
				return
			}
			var sets []*model.RuleSet
			for i, p := range all {
				if p != first[i] {
					t.Errorf("%s was read again", p.Ref())
				}
				rs, err := p.RuleSet()
				if err != nil {
					t.Error(err)
					return
				}
				sets = append(sets, rs)
			}
			model.Merge(sets...)
			for _, rs := range sets {
				rs.Name, rs.From = "changed", model.FromPack
				clear(rs.Sinks)
				clear(rs.Sources)
				clear(rs.Propagators)
			}
			clear(all)
		}()
	}
	wg.Wait()
	before := builtin.Assembled()
	y, err := builtin.Layer(nil, modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	again, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range again {
		got, err := p.RuleSet()
		if err != nil {
			t.Fatal(err)
		}
		want, err := y.RuleSet(p.File())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the shared rules are not those of the file any more", p.Ref())
		}
	}
	if after := builtin.Assembled(); after != before {
		t.Errorf("%d shipped sets were made a second time", after-before)
	}
}
