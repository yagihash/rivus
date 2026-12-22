package taint

import "testing"

// capRepeatCut is the boundary between "the loop of a fold" (cut) and "two different closures" (kept): a cut that is too wide
// loses a path, and the loss is silent.
func TestCapRepeatCut(t *testing.T) {
	for _, c := range []struct {
		name string
		in   string
		want string
		cut  bool
	}{
		{"同じ閉包の別の添字は 2 つ目の手前で切る", "/F/cap:h:0/X/cap:h:1/Y", "/F/cap:h:0/X", true},
		{"同じ閉包の同じ添字の繰り返しも切る", "/cap:h:0/cap:h:0", "/cap:h:0", true},
		{"3 度目以降は最初の繰り返しで切る", "/cap:h:0/cap:h:1/cap:h:2", "/cap:h:0", true},
		{"別の閉包同士は切らない", "/cap:h:0/X/cap:g:0", "/cap:h:0/X/cap:g:0", false},
		{"cap: が 1 つだけなら切らない", "/F/cap:h:0/X/Y", "/F/cap:h:0/X/Y", false},
		{"cap: が無ければ切らない", "/F/X/Y", "/F/X/Y", false},
		{"空の path は切らない", "", "", false},
		{"capBase だけの step は数えない", "/cap:h/X/cap:h", "/cap:h/X/cap:h", false},
		{"capBase は値の step の前に来ても数えない", "/cap:h/cap:h:0/X", "/cap:h/cap:h:0/X", false},
		{"capBase と値の step が混ざっても値の step だけを数える", "/cap:h/cap:h:0/cap:h/cap:h:1", "/cap:h/cap:h:0/cap:h", true},
		{"実際の capSeg の形(同じ閉包)", "/F" + "/" + capSeg("f", 0) + "/" + capSeg("f", 1), "/F/" + capSeg("f", 0), true},
		{"実際の capSeg の形(別の閉包)", "/F" + "/" + capSeg("f", 0) + "/" + capSeg("g", 0), "/F/" + capSeg("f", 0) + "/" + capSeg("g", 0), false},
		{"実際の capBase の形は数えない", capBaseStep("f") + "/" + capSeg("f", 0), capBaseStep("f") + "/" + capSeg("f", 0), false},
	} {
		got, cut := capRepeatCut(c.in)
		if got != c.want || cut != c.cut {
			t.Errorf("%s: capRepeatCut(%q) = (%q, %v), want (%q, %v)", c.name, c.in, got, cut, c.want, c.cut)
		}
	}
}

func capBaseStep(fn closureName) string { return "/" + capBase(fn) }

// pathTruncFree cuts at the repeat first, then the depth limit applies to what is left; it says it cut either way.
func TestPathTruncFreeAfterCapRepeatCut(t *testing.T) {
	for _, c := range []struct {
		name string
		in   string
		k    int
		want string
		cut  bool
	}{
		{"繰り返しだけで切る(深さの上限内)", "/A/cap:h:0/cap:h:1", 5, "/A/cap:h:0", true},
		{"繰り返しで切った後がさらに深さの上限で切られる", "/A/B/C/D/cap:h:0/cap:h:1", 2, "/A/B", true},
		{"繰り返しが無ければ深さの上限だけで判断する", "/A/B/C", 5, "/A/B/C", false},
		{"別の閉包同士は繰り返しとして切らない", "/A/cap:h:0/cap:g:0", 5, "/A/cap:h:0/cap:g:0", false},
	} {
		got, cut := pathTruncFree(c.in, c.k, 0)
		if got != c.want || cut != c.cut {
			t.Errorf("%s: pathTruncFree(%q, %d, 0) = (%q, %v), want (%q, %v)", c.name, c.in, c.k, got, cut, c.want, c.cut)
		}
	}
}
