package main

import (
	"strings"
	"testing"
)

// writeSentryProject is a program that vendors stubs of sentry-go. The bodies of the stubs do the opposite of what the shipped
// rows say (a function that carries a value drops it, one that only sends keeps it where the program reads it back, one that
// calls a callback does not), so a finding tells whether the rows or the bodies were used.
func writeSentryProject(t *testing.T, version, main string) string {
	t.Helper()
	root := t.TempDir()
	const sentry = "github.com/getsentry/sentry-go"
	writeTree(t, root, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.21\n\nrequire " + sentry + " " + version + "\n",
		"vendor/modules.txt": "# " + sentry + " " + version + "\n## explicit; go 1.21\n" +
			sentry + "\n" + sentry + "/attribute\n",
		"vendor/" + sentry + "/attribute/attribute.go": `package attribute

type KeyValue struct{ V string }

func String(k, v string) KeyValue { return KeyValue{} }
`,
		"vendor/" + sentry + "/sentry.go": `package sentry

import (
	"context"
	"net/http"
)

var last string

type Span struct{ Op, Description string }

type SpanOption func(*Span)

func StartSpan(ctx context.Context, op string, o ...SpanOption) *Span { return &Span{} }
func (s *Span) Context() context.Context                             { return context.Background() }
func (s *Span) ToBaggage() string                                    { return "" }
func WithDescription(d string) SpanOption                            { return func(s *Span) { s.Description = d } }
func ContinueFromRequest(r *http.Request) SpanOption                 { return func(s *Span) {} }

type Request struct{ URL string }

func NewRequest(r *http.Request) *Request { return &Request{} }

type Scope struct{}

func (s *Scope) SetTag(k, v string)    { last = v }
func WithScope(f func(s *Scope))       {}
func CaptureMessage(m string)          { last = m }
func Last() string                     { return last }

func WithMonitor(slug string, c *int, f func() error) error { return nil }

type Event struct{ Message string }

type ClientOptions struct{ BeforeSend func(e *Event) *Event }

func Init(o ClientOptions) error { return nil }
`,
		"main.go": main,
	})
	return root
}

// The shipped Sentry pack stands for the bodies: a value is carried, a function that sends it to Sentry ends it, and a
// callback given to the library is called.
func TestSentryReplacementPack(t *testing.T) {
	const ref = "go/sentry-replace"
	const sentry = `"github.com/getsentry/sentry-go"`
	cases := []struct {
		name, imports, body string
		// whether there is a finding with the pack, and with the bodies read
		rows, bodies bool
	}{
		{
			name: "a span keeps the context",
			imports: `"context"
	` + sentry,
			body: `		span := sentry.StartSpan(context.WithValue(r.Context(), "k", q), "op")
		exec.Command(span.Context().Value("k").(string)).Run()`,
			rows: true,
		},
		{
			name:    "a request of an event keeps the values of the request",
			imports: sentry,
			body: `		req := &http.Request{Host: q}
		exec.Command(sentry.NewRequest(req).URL).Run()`,
			rows: true,
		},
		{
			name:    "an attribute carries",
			imports: `"github.com/getsentry/sentry-go/attribute"`,
			body:    `		exec.Command(attribute.String("k", q).V).Run()`,
			rows:    true,
		},
		{
			name:    "a message ends the value",
			imports: sentry,
			body: `		sentry.CaptureMessage(q)
		exec.Command(sentry.Last()).Run()`,
			bodies: true,
		},
		{
			name:    "a tag ends the value",
			imports: sentry,
			body: `		(&sentry.Scope{}).SetTag("k", q)
		exec.Command(sentry.Last()).Run()`,
			bodies: true,
		},
		{
			name:    "a callback of a scope is called",
			imports: sentry,
			body:    `		sentry.WithScope(func(s *sentry.Scope) { exec.Command(q).Run() })`,
			rows:    true,
			// A function literal is analysed whether or not the body calls it.
			bodies: true,
		},
		{
			name: "a monitor gives back the error of its function",
			imports: `"errors"
	` + sentry,
			body: `		err := sentry.WithMonitor("job", nil, func() error { return errors.New(q) })
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := writeSentryProject(t, "v0.50.1", otelMain(c.imports, c.body))
			rep := analyzeAt(t, dir)
			if got := len(rep.Findings) > 0; got != c.rows {
				t.Errorf("with the pack: finding = %v, want %v", got, c.rows)
			}
			if l, not := packOf(rep, ref); l == nil || l.BodiesReplaced == 0 {
				t.Errorf("loaded = %+v, not loaded = %+v", l, not)
			}
			read := analyzeAt(t, dir, "-rules-exclude", "builtin:sentry-replace")
			if got := len(read.Findings) > 0; got != c.bodies {
				t.Errorf("with the bodies read: finding = %v, want %v", got, c.bodies)
			}
		})
	}
	// The paths that no row can say are missed. A function handed to the library leaves a note.
	for _, c := range []struct {
		name, imports, body string
		noted               bool
	}{
		{
			name: "the name of a span read back from its field",
			imports: `"context"
	` + sentry,
			body: `		s := sentry.StartSpan(context.Background(), q)
		exec.Command(s.Op).Run()`,
		},
		{
			name: "the description of an option read back from the span",
			imports: `"context"
	` + sentry,
			body: `		s := sentry.StartSpan(context.Background(), "op", sentry.WithDescription(q))
		exec.Command(s.Description).Run()`,
			noted: true,
		},
		{
			name: "the baggage that an option takes from a request",
			imports: `"context"
	` + sentry,
			body: `		_ = q
		s := sentry.StartSpan(context.Background(), "op", sentry.ContinueFromRequest(r))
		exec.Command(s.ToBaggage()).Run()`,
			noted: true,
		},
		{
			name:    "the event given to a function of the options",
			imports: sentry,
			body: `		sentry.Init(sentry.ClientOptions{BeforeSend: func(e *sentry.Event) *sentry.Event {
			exec.Command(e.Message).Run()
			return e
		}})
		sentry.CaptureMessage(q)`,
			noted: true,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			rep := analyzeAt(t, writeSentryProject(t, "v0.50.1", otelMain(c.imports, c.body)))
			if len(rep.Findings) != 0 || rep.Summary.Unread != nil {
				t.Errorf("findings = %d, unread = %+v, want no finding of a program that was read", len(rep.Findings), rep.Summary.Unread)
			}
			noted := false
			for _, u := range rep.Uncertainties {
				noted = noted || strings.HasPrefix(u.Detail, "func_value_into_dependency")
			}
			if noted != c.noted {
				t.Errorf("func_value_into_dependency = %v, want %v", noted, c.noted)
			}
		})
	}
	t.Run("a program that does not use the library", func(t *testing.T) {
		dir := t.TempDir()
		writeTree(t, dir, map[string]string{
			"go.mod":  "module example.com/app\n\ngo 1.21\n",
			"main.go": otelMain("", "		exec.Command(q).Run()"),
		})
		rep := analyzeAt(t, dir)
		if len(rep.Findings) == 0 {
			t.Error("no finding")
		}
		if rep.Summary.Packs != nil {
			if l, not := packOf(rep, ref); l != nil || not != nil {
				t.Errorf("loaded = %+v, not loaded = %+v", l, not)
			}
		}
	})
}
