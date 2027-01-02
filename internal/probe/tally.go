package probe

import "cmp"

// Tally counts what Each found. Flows are the entries of the functions that were compared; the other numbers count
// functions, as nothing tells the flows of one that was not.
type Tally struct {
	// Flows are the entries by verdict, of the functions that a row names and that were not cut short.
	Flows map[Verdict]int
	// Trusted are the functions compared trusting the rows of their callees, and TrustedFlows their entries by verdict.
	// Their NotInRow are flows of the bodies and count in Flows.
	Trusted      int
	TrustedFlows map[Verdict]int
	// Cut are the functions that were not compared because the analysis was cut: by the limit of the package that cut
	// them (of its process, or of the run of their batch), and under Done those that the limit of one function, or another
	// cut of the engine, reached.
	Cut map[Outcome]int
	// NoBody are the functions that a row names and that have no body to read (Report.NoBody).
	NoBody int
	// NoRow are the exported functions of the packages that no row names.
	NoRow int
	// Failed are the functions of the packages that could not be probed.
	Failed int
	// NotLoaded and NotStarted are the functions of the packages that could not be loaded and of those not begun.
	NotLoaded, NotStarted int
}

// TallyOf counts the reports.
func TallyOf(reports []PackageReport) Tally {
	t := Tally{Flows: map[Verdict]int{}, TrustedFlows: map[Verdict]int{}, Cut: map[Outcome]int{}}
	for _, r := range reports {
		switch r.Outcome {
		case Failed:
			t.Failed += len(r.Symbols)
		case NotLoaded:
			t.NotLoaded += len(r.Symbols)
		case NotStarted:
			t.NotStarted += len(r.Symbols)
		case OutOfTime, OutOfMemory:
			t.Cut[r.Outcome] += len(r.Symbols)
		case Done:
			t.NoBody += len(r.Report.NoBody)
			t.NoRow += len(r.Report.Missing)
			for _, f := range r.Report.Funcs {
				switch {
				case f.NoRow:
				case f.Cut:
					t.Cut[cmp.Or(f.CutBy, Done)]++
				case f.Trusted != nil:
					t.Trusted++
					for _, e := range f.Entries {
						if e.Verdict == NotInRow {
							t.Flows[e.Verdict]++
						} else {
							t.TrustedFlows[e.Verdict]++
						}
					}
				default:
					for _, e := range f.Entries {
						t.Flows[e.Verdict]++
					}
				}
			}
		}
	}
	return t
}
