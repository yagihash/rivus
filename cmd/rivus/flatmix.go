package main

import "os"

// flatMixOnlyEnv says whether the experiment of taint.Options.FlatMixOnly is on (RIVUS_FLAT_MIX_ONLY=1). It is read from the
// environment, not a flag, so that it stays out of the usage until the experiment is decided.
func flatMixOnlyEnv() bool { return os.Getenv("RIVUS_FLAT_MIX_ONLY") == "1" }
