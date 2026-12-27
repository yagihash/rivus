package taint

// zz.Out is a sink that takes user_input alone: what a request, a call of a service, the command line, the name of an
// entry of an archive, a commit and a validation say.
const (
	outSinkModel = `model: t/sink
language: go
entries:
- function: zz.Out
  used_as: [{label: sql.statement, at: arg0}]
`
	outSinkRules = `rules:
- rule: injection
  pairs:
  - pair: input
    value_from: [{label: http.*}, {label: rpc.*}, {label: cli.*}, {label: vcs.*}, {label: archive.entry_name}, {label: validation.target}]
    used_as: [{label: sql.statement}]
`
)
