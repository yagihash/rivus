package guardlimit

import "example.com/cases/lib"

// In the analysis of pick alone the two ways to the sanitized value join and no guard describes it. With "deep" given
// for mode only the way under the five conditions runs: more guards than are kept, in that analysis only.
func pick(s, mode string, a, b, c, d, e bool) string {
	x := ""
	switch mode {
	case "flat":
		x = lib.Sanitize(s)
	default:
		if a {
			if b {
				if c {
					if d {
						if e {
							x = lib.Sanitize(s)
						}
					}
				}
			}
		}
	}
	return x
}

func SpecializedOverLimit(a, b, c, d, e bool) {
	lib.Sink(pick(lib.Source(), "deep", a, b, c, d, e))
}
