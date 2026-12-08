// Package capstop holds a closure that is passed to a function of the project which calls it, where the analysis of that
// function is stopped before it reaches the call (internal/taint/capstop_test.go runs it with a small budget). The flow
// must not be lost without a word: the closure keeps its assumed_call.
package capstop

import "example.com/cases/lib"

// heavyApply calls f after much work: with a small budget its analysis stops before the call.
func heavyApply(f func() string, s string) string {
	v0 := s
	v1 := v0 + s
	v2 := v1 + s
	v3 := v2 + s
	v4 := v3 + s
	v5 := v4 + s
	v6 := v5 + s
	v7 := v6 + s
	v8 := v7 + s
	v9 := v8 + s
	v10 := v9 + s
	v11 := v10 + s
	v12 := v11 + s
	v13 := v12 + s
	v14 := v13 + s
	v15 := v14 + s
	v16 := v15 + s
	v17 := v16 + s
	v18 := v17 + s
	v19 := v18 + s
	v20 := v19 + s
	v21 := v20 + s
	v22 := v21 + s
	v23 := v22 + s
	v24 := v23 + s
	v25 := v24 + s
	v26 := v25 + s
	v27 := v26 + s
	v28 := v27 + s
	v29 := v28 + s
	v30 := v29 + s
	v31 := v30 + s
	v32 := v31 + s
	v33 := v32 + s
	v34 := v33 + s
	v35 := v34 + s
	v36 := v35 + s
	v37 := v36 + s
	v38 := v37 + s
	v39 := v38 + s
	v40 := v39 + s
	v41 := v40 + s
	v42 := v41 + s
	v43 := v42 + s
	v44 := v43 + s
	v45 := v44 + s
	v46 := v45 + s
	v47 := v46 + s
	v48 := v47 + s
	v49 := v48 + s
	v50 := v49 + s
	v51 := v50 + s
	v52 := v51 + s
	v53 := v52 + s
	v54 := v53 + s
	v55 := v54 + s
	v56 := v55 + s
	v57 := v56 + s
	v58 := v57 + s
	v59 := v58 + s
	v60 := v59 + s
	v61 := v60 + s
	v62 := v61 + s
	v63 := v62 + s
	v64 := v63 + s
	v65 := v64 + s
	v66 := v65 + s
	v67 := v66 + s
	v68 := v67 + s
	v69 := v68 + s
	v70 := v69 + s
	v71 := v70 + s
	v72 := v71 + s
	v73 := v72 + s
	v74 := v73 + s
	v75 := v74 + s
	v76 := v75 + s
	v77 := v76 + s
	v78 := v77 + s
	v79 := v78 + s
	v80 := v79 + s
	v81 := v80 + s
	v82 := v81 + s
	v83 := v82 + s
	v84 := v83 + s
	v85 := v84 + s
	v86 := v85 + s
	v87 := v86 + s
	v88 := v87 + s
	v89 := v88 + s
	v90 := v89 + s
	v91 := v90 + s
	v92 := v91 + s
	v93 := v92 + s
	v94 := v93 + s
	v95 := v94 + s
	v96 := v95 + s
	v97 := v96 + s
	v98 := v97 + s
	v99 := v98 + s
	v100 := v99 + s
	v101 := v100 + s
	v102 := v101 + s
	v103 := v102 + s
	v104 := v103 + s
	v105 := v104 + s
	v106 := v105 + s
	v107 := v106 + s
	v108 := v107 + s
	v109 := v108 + s
	v110 := v109 + s
	v111 := v110 + s
	v112 := v111 + s
	v113 := v112 + s
	v114 := v113 + s
	v115 := v114 + s
	v116 := v115 + s
	v117 := v116 + s
	v118 := v117 + s
	v119 := v118 + s
	_ = v119
	return f()
}

// The sink is in the closure: the flow goes through the call of f in heavyApply, or through the assumed_call here.
func Stopped() {
	x := lib.Source() // @source(stopped)
	_ = heavyApply(func() string {
		lib.Sink(x) // @sink(stopped)
		return ""
	}, "c")
}
