package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// ruleFileName is the rule file that the conversion of the sinks of every file makes.
const ruleFileName = "default-rules.yaml"

// sinkRule is the rule of one category: what a row of the category is used as, and which sources the rule is about.
type sinkRule struct {
	id string
	// uses are the labels of used_as of the category. A use takes the first one, but for those of otherUse.
	uses []string
	// from is value_from of the first pair, the one about every use of those labels.
	from any
	// takes says which `accepts` of a current row the rule can say.
	takes takes
	// notReported are the reserved checks that keep the rule from reporting.
	notReported []string
}

type takes int

const (
	// takesAll: a row without accepts. The first pair picks every source.
	takesAll takes = iota
	// takesUserInput: a row with accepts user_input. The first pair picks only the bundled sources of that name.
	takesUserInput
	// takesEither: the first pair picks every source but file.content, which is user_input and the sources of a user.
	// A row without accepts is also named by its function in a second pair, about file.content, so that it takes every
	// value, and keeps the identity of its findings, which is made of what it accepts.
	takesEither
)

var (
	exceptFileContent = map[string]any{"any_except": []string{"file.content"}}
	number            = []string{"converted.number"}
	numberAndHost     = []string{"converted.number", "url.host_fixed"}
)

var sinkRules = []sinkRule{
	{"sql_injection", []string{"sql.statement"}, exceptFileContent, takesEither, number},
	{"ssrf", []string{"url.request_target", "network.address"}, exceptFileContent, takesEither, numberAndHost},
	{"path_traversal", []string{"file.path"}, exceptFileContent, takesEither, number},
	{"open_redirect", []string{"http.redirect_location"}, exceptFileContent, takesEither, numberAndHost},
	{"command_injection", []string{"process.program", "process.arguments"}, exceptFileContent, takesEither, number},
	{"xss", []string{"html.response_body", "html.markup"}, labelList("http.*", "rpc.*", "cli.*", "vcs.*", "archive.entry_name", "validation.target"), takesUserInput, number},
	{"resource_name", []string{"api.resource_name"}, map[string]any{"any_except": []string{"store.read"}}, takesAll, number},
}

func labelList(names ...string) []map[string]any {
	var out []map[string]any
	for _, n := range names {
		out = append(out, map[string]any{"label": n})
	}
	return out
}

// networkAddresses are the functions of ssrf that are given an address to connect to and not the URL of a request.
var networkAddresses = []string{
	"(*net.Dialer).Dial", "(*net.Dialer).DialContext", "crypto/tls.Dial", "net.Dial", "net.DialTimeout", "net/smtp.Dial",
	"google.golang.org/grpc.Dial", "google.golang.org/grpc.DialContext", "google.golang.org/grpc.NewClient",
	"dart:io#HttpClient.get", "dart:io#HttpClient.open", "dart:io#HttpClient.post", "dart:io#Socket.connect",
	"package:grpc/src/client/http2_channel.dart#ClientChannel.new",
	"std::net::TcpStream::connect", "std::net::UdpSocket::connect",
}

// programAt is the place of the program that a function of command_injection starts; its other places are arguments.
var programAt = map[string]string{
	"os/exec.Command": "args", "os/exec.CommandContext": "arg1", "os.StartProcess": "arg0",
	"dart:io#Process.run": "arg0", "dart:io#Process.runSync": "arg0", "dart:io#Process.start": "arg0",
	"std::process::Command::new": "arg0",
}

// useLabel is the label of the use of a function at a place. The labels of one category are all of its one rule, so
// the choice changes nothing of what is found.
func useLabel(r sinkRule, function, at string) string {
	switch r.id {
	case "ssrf":
		if slices.Contains(networkAddresses, function) {
			return "network.address"
		}
	case "command_injection":
		if programAt[function] != at {
			return "process.arguments"
		}
	case "xss":
		if strings.HasPrefix(function, "dart:html#") {
			return "html.markup"
		}
	}
	return r.uses[0]
}

// fileContentUse is a place that the second pair of a rule names by its function.
type fileContentUse struct{ rule, function, at string }

// partAt is the position of the field below a position, as a model file writes it.
func partAt(base, field string) string {
	for _, step := range strings.Split(field, ".") {
		switch {
		case step == "[]":
			base += step
		// a field of such a name is read as something else unless it is quoted
		case modelfile.QuotedOnly(step):
			base += `."` + step + `"`
		default:
			base += "." + step
		}
	}
	return base
}

// basePosition is the position of an argument, of a named argument or, with neither, of the receiver.
func basePosition(arg *int, named string) string {
	switch {
	case arg != nil:
		return fmt.Sprintf("arg%d", *arg)
	case named != "":
		return "named." + named
	}
	return "recv"
}

// sinkPlaces are the places of a sink, or the key that no use can say.
func (c *converter) sinkPlaces(s model.Sink) (places []string, unknown string) {
	if s.Recv && s.Field == "" {
		return nil, "recv" // a use is at a part of the receiver only
	}
	// recv of a model file of Rust is another name of arg0
	if c.lang == "rust" && (s.Recv || slices.ContainsFunc(s.Parts, func(p model.SinkPart) bool { return p.Recv })) {
		return nil, "recv"
	}
	parts := s.PartList()
	if s.Field != "" && parts == nil {
		return nil, "field"
	}
	if s.Field == "" { // else args, named and recv say where the field is
		for _, i := range s.Args {
			places = append(places, fmt.Sprintf("arg%d", i))
		}
		for _, n := range s.Named {
			places = append(places, "named."+n)
		}
	}
	for _, p := range parts {
		places = append(places, partAt(basePosition(p.Arg, p.Named), p.Field))
	}
	if len(places) == 0 {
		places = []string{"args"}
	}
	return places, ""
}

// sink converts a sink to the uses of its function, and keeps what the rule file has to name. A row
// with any key that is not converted is left out, since it can change what the places mean.
func (c *converter) sink(s model.Sink) {
	said, unknown := provenance(s.Provenance)
	unknown = append(unknown, setKeys(s, append([]string{"symbol", "args", "recv", "named", "field", "parts", "accepts", "category"}, conditionKeys...)...)...)
	i := slices.IndexFunc(sinkRules, func(r sinkRule) bool { return r.id == s.Category })
	userInput := slices.Equal(s.Accepts, []string{"user_input"})
	switch {
	case i < 0:
		unknown = append(unknown, "category "+s.Category)
	case len(s.Accepts) > 0 && !userInput,
		sinkRules[i].takes == takesAll && userInput,
		sinkRules[i].takes == takesUserInput && !userInput:
		unknown = append(unknown, "accepts of "+s.Category)
	}
	places, key := c.sinkPlaces(s)
	if key != "" {
		unknown = append(unknown, key)
	}
	when, key := c.useConditions(s)
	if key != "" {
		unknown = append(unknown, key)
	}
	// the second pair of the rule would name the function, and a use with conditions cannot be at such a place
	if len(when) > 0 && i >= 0 && sinkRules[i].takes == takesEither && !userInput {
		unknown = append(unknown, "conditions without accepts")
	}
	if len(unknown) > 0 {
		slices.Sort(unknown) // a key stops the row once
		for _, k := range slices.Compact(unknown) {
			c.left[k]++
		}
		return
	}
	c.done.Sinks = append(c.done.Sinks, s)
	r := sinkRules[i]
	row := c.row("function", s.Symbol, said)
	for _, at := range places {
		use := map[string]any{"label": useLabel(r, s.Symbol, at), "at": at}
		maps.Copy(use, when)
		push(row, "used_as", use)
		if r.takes == takesEither && !userInput {
			c.fileContent = append(c.fileContent, fileContentUse{r.id, s.Symbol, at})
		}
	}
}

// ruleFile is the rule file of the sinks of the converted files.
func ruleFile(all []*converted) (modelfile.File, error) {
	var rules []map[string]any
	for _, r := range sinkRules {
		var uses, named []map[string]any
		for _, l := range r.uses {
			uses = append(uses, map[string]any{"label": l})
		}
		for _, c := range all {
			for _, u := range c.fileContent {
				if u.rule == r.id {
					named = append(named, map[string]any{"function": u.function, "at": u.at})
				}
			}
		}
		pairs := []map[string]any{{"pair": "input", "value_from": r.from, "used_as": uses}}
		if named != nil {
			pairs = append(pairs, map[string]any{"pair": "file_content", "value_from": labelList("file.content"), "used_as": named})
		}
		rules = append(rules, map[string]any{"rule": r.id, "pairs": pairs, "not_reported_when_checked": r.notReported})
	}
	var doc yaml.Node
	if err := doc.Encode(map[string]any{"rule_set": "rivus/default", "rules": rules}); err != nil {
		return modelfile.File{}, fmt.Errorf("%s: %w", ruleFileName, err)
	}
	orderKeys(&doc)
	data, err := yaml.Marshal(&doc)
	if err != nil {
		return modelfile.File{}, fmt.Errorf("%s: %w", ruleFileName, err)
	}
	return modelfile.File{Name: ruleFileName, Data: data, Bundled: true}, nil
}
