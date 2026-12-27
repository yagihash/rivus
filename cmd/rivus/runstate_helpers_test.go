package main

// withRun gives options whose settings are written as a literal the run state that newAnalyzeOpts makes.
func withRun(o analyzeOpts) *analyzeOpts {
	n := newAnalyzeOpts()
	o.commonRun, o.runState = n.commonRun, n.runState
	return &o
}

// withRead is withRun for the settings of common alone.
func withRead(c common) *common {
	c.commonRun = newCommon().commonRun
	return &c
}
