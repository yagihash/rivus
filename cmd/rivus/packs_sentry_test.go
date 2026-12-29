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
		"go.mod": "module example.com/app\n\ngo 1.21\n\nrequire (\n" + sentry + " " + version + "\n" + sentry + "/gin " + version + "\n" +
			sentry + "/sql " + version + "\n" + sentry + "/zap " + version + "\n" +
			sentry + "/echo " + version + "\n" + sentry + "/fasthttp " + version + "\n" + sentry + "/logrus " + version + "\n)\n",
		"vendor/modules.txt": "# " + sentry + " " + version + "\n## explicit; go 1.21\n" +
			sentry + "\n" + sentry + "/attribute\n" +
			"# " + sentry + "/gin " + version + "\n## explicit; go 1.21\n" + sentry + "/gin\n" +
			"# " + sentry + "/sql " + version + "\n## explicit; go 1.21\n" + sentry + "/sql\n" +
			"# " + sentry + "/zap " + version + "\n## explicit; go 1.21\n" + sentry + "/zap\n" +
			"# " + sentry + "/echo " + version + "\n## explicit; go 1.21\n" + sentry + "/echo\n" +
			"# " + sentry + "/fasthttp " + version + "\n## explicit; go 1.21\n" + sentry + "/fasthttp\n" +
			"# " + sentry + "/logrus " + version + "\n## explicit; go 1.21\n" + sentry + "/logrus\n",
		"vendor/" + sentry + "/attribute/attribute.go": `package attribute

type KeyValue struct{ V string }

func String(k, v string) KeyValue { return KeyValue{} }
`,
		"vendor/" + sentry + "/gin/gin.go": `package gin

import sentry "github.com/getsentry/sentry-go"

type Context struct{}

func SetHubOnContext(c *Context, h *sentry.Hub) {}
func GetHubFromContext(c *Context) *sentry.Hub  { return &sentry.Hub{} }
`,
		"vendor/" + sentry + "/sql/sql.go": `package sql

import "errors"

type DB struct{}

func Open(driverName, dataSourceName string) (*DB, error) { return &DB{}, errors.New("") }
func Register(name string, drv any) error                   { return nil }

type Option struct{ V string }

func WithDatabaseName(name string) Option           { return Option{V: name} }
func WrapDriver(drv any, o ...Option) (any, error)    { return o, nil }
func WrapConnector(c any, o ...Option) (any, error) { return o, nil }
`,
		"vendor/" + sentry + "/zap/zap.go": `package zap

import (
	"context"
	"errors"
)

type Field struct{ Interface any }

func Context(ctx context.Context) Field { return Field{} }

type Entry struct{ Message string }

type SentryCore struct{ option Option }

type Option struct{ Level []string }

func NewSentryCore(ctx context.Context, o Option) *SentryCore { return &SentryCore{option: o} }
func (c *SentryCore) With(f []Field) *SentryCore  { return &SentryCore{} }
func (c *SentryCore) Sync() error                 { return errors.New("") }
func (c *SentryCore) Write(e Entry, f []Field) error { return errors.New(e.Message) }
`,
		"vendor/" + sentry + "/echo/echo.go": `package echo

import sentry "github.com/getsentry/sentry-go"

type Context struct{}

func SetHubOnContext(c *Context, h *sentry.Hub) {}
func GetHubFromContext(c *Context) *sentry.Hub  { return &sentry.Hub{} }
`,
		"vendor/" + sentry + "/fasthttp/fasthttp.go": `package fasthttp

import sentry "github.com/getsentry/sentry-go"

type Context struct{}

func SetHubOnContext(c *Context, h *sentry.Hub) {}
func GetHubFromContext(c *Context) *sentry.Hub  { return &sentry.Hub{} }
`,
		"vendor/" + sentry + "/logrus/logrus.go": `package logrus

import (
	"errors"

	sentry "github.com/getsentry/sentry-go"
)

type Hook struct {
	options sentry.ClientOptions
	client  *sentry.Client
}

func NewLogHook(levels []string, o sentry.ClientOptions) (*Hook, error) {
	return &Hook{options: o}, errors.New("")
}

func NewLogHookFromClient(levels []string, c *sentry.Client) *Hook { return &Hook{client: c} }
func New(levels []string, o sentry.ClientOptions) (*Hook, error)        { return &Hook{}, nil }
func NewEventHook(levels []string, o sentry.ClientOptions) (*Hook, error) { return &Hook{}, nil }
`,
		"vendor/" + sentry + "/sentry.go": `package sentry

import (
	"context"
	"net/http"
)

var last string

type TraceID [16]byte

func (id TraceID) Hex() []byte                  { return nil }
func (id TraceID) String() string               { return "" }
func (id TraceID) MarshalText() ([]byte, error) { return nil, nil }

type SpanID [8]byte

func (id SpanID) Hex() []byte                  { return nil }
func (id SpanID) String() string               { return "" }
func (id SpanID) MarshalText() ([]byte, error) { return nil, nil }

func (s *Span) ToSentryTrace() string                  { return "" }
func (s *Span) ToTraceparent() string                  { return "" }
func (s *Span) MarshalJSON() ([]byte, error)           { return nil, nil }
func (s *Span) SetContext(k string, v map[string]any)  {}
func (h *Hub) GetTraceparent() string                  { return "" }
func (h *Hub) GetTraceparentW3C() string               { return "" }
func (h *Hub) LastEventID() EventID                    { return "" }
func (h *Hub) AddBreadcrumb(b *Breadcrumb, hint any)   {}
func (h *Hub) Scope() *Scope                           { return &Scope{} }

type User struct{ ID string }
type Breadcrumb struct{ Message string }
type Attachment struct{ Filename string }

func (s *Scope) AddBreadcrumb(b *Breadcrumb, limit int) {}
func (s *Scope) AddAttachment(a *Attachment)            {}
func (s *Scope) SetUser(u User)                         {}
func (s *Scope) SetRequest(r *http.Request)             {}
func (s *Scope) SetRequestBody(b []byte)                {}
func (s *Scope) SetTags(tags map[string]string)         {}
func (s *Scope) SetContext(k string, v map[string]any)  {}
func (s *Scope) SetContexts(c map[string]map[string]any) {}
func (s *Scope) SetFingerprint(f []string)              {}
func (s *Scope) SetLevel(l Level)                       {}
func (s *Scope) SetExtra(k string, v any)               {}
func (s *Scope) SetExtras(e map[string]any)             {}
func (s *Scope) SetAttributes(a ...string)              {}

type Span struct {
	TraceID         TraceID
	SpanID          SpanID
	Op, Description string
	Tags            map[string]string
	Data            map[string]any
}

type SpanOption func(*Span)

func StartSpan(ctx context.Context, op string, o ...SpanOption) *Span { return &Span{} }
func (s *Span) Context() context.Context                             { return context.Background() }
func (s *Span) ToBaggage() string                                    { return "" }
func (s *Span) SetTag(k, v string)                                   {}
func (s *Span) SetData(k string, v any)                              {}
func WithDescription(d string) SpanOption                            { return func(s *Span) {} }
func ContinueFromRequest(r *http.Request) SpanOption                 { return func(s *Span) {} }

type Request struct{ URL string }

func NewRequest(r *http.Request) *Request { return &Request{} }

type Scope struct{}

func NewScope() *Scope            { return &Scope{} }
func (s *Scope) SetSpan(p *Span)  {}
func (s *Scope) GetSpan() *Span   { return &Span{} }

type PropagationContext struct{ DSC string }

func (s *Scope) SetPropagationContext(p PropagationContext) {}
func (s *Span) SetDynamicSamplingContext(dsc string)        {}
func (h *Hub) GetBaggage() string                           { return "" }
func (h *Hub) WithScope(f func(s *Scope))                   {}
func (h *Hub) ConfigureScope(f func(s *Scope))              {}

func (s *Scope) SetTag(k, v string)    { last = v }
func WithScope(f func(s *Scope))       {}
func CaptureMessage(m string)          { last = m }
func Last() string                     { return last }

func WithMonitor(slug string, c *int, f func() error) error { return nil }

type EventID string

type Event struct {
	EventID EventID
	Message string
	Spans   []string
	Logs    []Log
}

type Log struct{ Body string }

func (e *Event) GetSpanCount() int   { return 0 }
func (e *Event) GetLogByteSize() int { return 0 }
func (l *Log) ApproximateSize() int  { return 0 }

func (e *Event) GetCategory() string { return e.Message }

type CheckIn struct{ ID EventID }

func (c *Client) CaptureEvent(e *Event, hint any, scope any) *EventID        { return nil }
func (h *Hub) CaptureCheckIn(c *CheckIn, monitorConfig any) *EventID         { return nil }
func CaptureEvent(e *Event) *EventID                                        { return nil }
func CaptureCheckIn(c *CheckIn, monitorConfig any) *EventID                 { return nil }
func (s *Scope) ApplyToEvent(e *Event, hint any, client *Client) *Event      { return &Event{} }

type MockLogEntry struct{ Attributes map[string]any }

func (m *MockLogEntry) String(k, v string) *MockLogEntry     { return &MockLogEntry{} }
func (m *MockLogEntry) Int(k string, v int) *MockLogEntry    { return &MockLogEntry{} }

type ClientOptions struct {
	BeforeSend func(e *Event) *Event
	Release    string
}

type Client struct{ V string }

func NewClient(o ClientOptions) (*Client, error) { return &Client{}, nil }
func (c *Client) Options() ClientOptions         { return ClientOptions{} }
func (c *Client) SetSDKIdentifier(id string)     {}
func (c *Client) GetSDKIdentifier() string       { return "" }

type Level string

type Event2 struct{ Level Level }

func (c *Client) EventFromMessage(m string, l Level) *Event2    { return &Event2{} }
func (c *Client) EventFromException(err error, l Level) *Event2 { return &Event2{} }

type Schedule struct{ Value string }

func CrontabSchedule(v string) Schedule            { return Schedule{} }
func IntervalSchedule(v, unit string) Schedule     { return Schedule{} }

type Hub struct{}

func NewHub(c *Client, s *Scope) *Hub  { return &Hub{} }
func (h *Hub) Client() *Client         { return &Client{} }
func (h *Hub) BindClient(c *Client)    {}
func (h *Hub) PushScope() *Scope      { return &Scope{} }

func Init(o ClientOptions) error { return nil }
func LastEventID() EventID          { return "" }
`,
		"main.go": main,
	})
	return root
}

// The shipped Sentry pack stands for the bodies: a value is carried, a function that sends it to Sentry ends it, and a
// callback given to the library is called.
func TestSentryReplacementPack(t *testing.T) {
	t.Parallel()
	const ref = "go/sentry-replace"
	const sentry = `"github.com/getsentry/sentry-go"`
	cases := []struct {
		name, imports, body string
		// whether there is a finding with the pack, and with the bodies read
		rows, bodies bool
		alone        bool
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
			name: "a scope gives back its span",
			imports: `"context"
	` + sentry,
			body: `		sc := sentry.NewScope()
		sc.SetSpan(sentry.StartSpan(context.WithValue(r.Context(), "k", q), "op"))
		exec.Command(sc.GetSpan().Context().Value("k").(string)).Run()`,
			rows: true,
		},
		{
			name:    "a client gives back its options",
			imports: sentry,
			body: `		c, _ := sentry.NewClient(sentry.ClientOptions{Release: q})
		exec.Command(c.Options().Release).Run()`,
			rows: true,
		},
		{
			name:    "a hub gives back its client",
			imports: sentry,
			body: `		c, _ := sentry.NewClient(sentry.ClientOptions{Release: q})
		exec.Command(sentry.NewHub(c, sentry.NewScope()).Client().Options().Release).Run()`,
			rows: true,
		},
		{
			name:    "a client bound to a hub comes back",
			imports: sentry,
			body: `		c, _ := sentry.NewClient(sentry.ClientOptions{Release: q})
		h := sentry.NewHub(nil, sentry.NewScope())
		h.BindClient(c)
		exec.Command(h.Client().Options().Release).Run()`,
			rows: true,
		},
		{
			name:    "a client gives back its SDK identifier",
			imports: sentry,
			body: `		c, _ := sentry.NewClient(sentry.ClientOptions{})
		c.SetSDKIdentifier(q)
		exec.Command(c.GetSDKIdentifier()).Run()`,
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
			name:    "an event of a client keeps its level",
			imports: sentry,
			body: `		c, _ := sentry.NewClient(sentry.ClientOptions{})
		exec.Command(string(c.EventFromMessage("m", sentry.Level(q)).Level)).Run()`,
			rows: true,
		},
		{
			name: "a scope pushed on a hub gives back the span",
			imports: `"context"
	` + sentry,
			body: `		sc := sentry.NewScope()
		sc.SetSpan(sentry.StartSpan(context.WithValue(r.Context(), "k", q), "op"))
		exec.Command(sentry.NewHub(nil, sc).PushScope().GetSpan().Context().Value("k").(string)).Run()`,
			rows: true,
		},
		{
			name:    "a schedule of a monitor holds its expression",
			imports: sentry,
			body:    `		exec.Command(sentry.CrontabSchedule(q).Value).Run()`,
			rows:    true,
		},
		{
			name:    "an interval schedule of a monitor holds its unit",
			imports: sentry,
			body:    `		exec.Command(sentry.IntervalSchedule("1", q).Value).Run()`,
			rows:    true,
		},
		{
			name:    "the error of a DSN that does not parse holds it",
			imports: sentry,
			body: `		err := sentry.Init(sentry.ClientOptions{Release: q})
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "the context of a request of gin keeps the hub",
			imports: sentry + `
	sentrygin "github.com/getsentry/sentry-go/gin"`,
			body: `		cl, _ := sentry.NewClient(sentry.ClientOptions{Release: q})
		c := &sentrygin.Context{}
		sentrygin.SetHubOnContext(c, sentry.NewHub(cl, sentry.NewScope()))
		exec.Command(sentrygin.GetHubFromContext(c).Client().Options().Release).Run()`,
			rows: true,
		},
		{
			name:    "the error of a database that does not open holds its driver name",
			imports: `"github.com/getsentry/sentry-go/sql"`,
			body: `		_, err := sql.Open(q, "d")
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name:    "the error of a driver that is not registered holds its name",
			imports: `"github.com/getsentry/sentry-go/sql"`,
			body: `		err := sql.Register(q, nil)
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "the error of an old logrus hook holds the DSN",
			imports: sentry + `
	sentrylogrus "github.com/getsentry/sentry-go/logrus"`,
			body: `		_, err := sentrylogrus.New(nil, sentry.ClientOptions{Release: q})
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "the error of a logrus event hook holds the DSN",
			imports: sentry + `
	sentrylogrus "github.com/getsentry/sentry-go/logrus"`,
			body: `		_, err := sentrylogrus.NewEventHook(nil, sentry.ClientOptions{Release: q})
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "a scope that a hub lends to a function gives back the span",
			imports: `"context"
	` + sentry,
			body: `		sc := sentry.NewScope()
		sc.SetSpan(sentry.StartSpan(context.WithValue(r.Context(), "k", q), "op"))
		sentry.NewHub(nil, sc).WithScope(func(s *sentry.Scope) {
			exec.Command(s.GetSpan().Context().Value("k").(string)).Run()
		})`,
			rows: true,
		},
		{
			name: "a scope that a hub configures gives back the span",
			imports: `"context"
	` + sentry,
			body: `		sc := sentry.NewScope()
		sc.SetSpan(sentry.StartSpan(context.WithValue(r.Context(), "k", q), "op"))
		sentry.NewHub(nil, sc).ConfigureScope(func(s *sentry.Scope) {
			exec.Command(s.GetSpan().Context().Value("k").(string)).Run()
		})`,
			rows: true,
		},
		{
			name:    "the error of a database that does not open holds its data source",
			imports: `"github.com/getsentry/sentry-go/sql"`,
			body: `		_, err := sql.Open("d", q)
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "a field of zap keeps the context",
			imports: `"context"
	sentryzap "github.com/getsentry/sentry-go/zap"`,
			body: `		f := sentryzap.Context(context.WithValue(r.Context(), "k", q))
		exec.Command(f.Interface.(context.Context).Value("k").(string)).Run()`,
			rows: true,
		},
		{
			name:    "an event of an exception keeps its level",
			imports: sentry,
			body: `		c, _ := sentry.NewClient(sentry.ClientOptions{})
		exec.Command(string(c.EventFromException(nil, sentry.Level(q)).Level)).Run()`,
			rows: true,
		},
		{
			name:    "the error of a client of a DSN that does not parse holds it",
			imports: sentry,
			body: `		_, err := sentry.NewClient(sentry.ClientOptions{Release: q})
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "the error of a logrus hook holds the DSN",
			imports: sentry + `
	sentrylogrus "github.com/getsentry/sentry-go/logrus"`,
			body: `		_, err := sentrylogrus.NewLogHook(nil, sentry.ClientOptions{Release: q})
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name: "a logrus hook holds its levels",
			imports: `"fmt"
	` + sentry + `
	sentrylogrus "github.com/getsentry/sentry-go/logrus"`,
			body: `		h, _ := sentrylogrus.NewLogHook([]string{q}, sentry.ClientOptions{})
		exec.Command(fmt.Sprint(h)).Run()`,
			rows: true,
		},
		{
			name: "a logrus hook gives back nothing of its options",
			imports: `"fmt"
	` + sentry + `
	sentrylogrus "github.com/getsentry/sentry-go/logrus"`,
			body: `		h, _ := sentrylogrus.NewLogHook(nil, sentry.ClientOptions{Release: q})
		exec.Command(fmt.Sprint(h)).Run()`,
			bodies: true,
		},
		{
			name: "a logrus hook of a client holds its levels",
			imports: `"fmt"
	sentrylogrus "github.com/getsentry/sentry-go/logrus"`,
			body: `		exec.Command(fmt.Sprint(sentrylogrus.NewLogHookFromClient([]string{q}, nil))).Run()`,
			rows: true,
		},
		{
			name: "a logrus hook of a client gives back nothing of the client",
			imports: `"fmt"
	` + sentry + `
	sentrylogrus "github.com/getsentry/sentry-go/logrus"`,
			body: `		c := &sentry.Client{V: q}
		exec.Command(fmt.Sprint(sentrylogrus.NewLogHookFromClient(nil, c))).Run()`,
			bodies: true,
		},
		{
			name: "a core of zap holds its context",
			imports: `"context"
	"fmt"
	sentryzap "github.com/getsentry/sentry-go/zap"`,
			body: `		c := sentryzap.NewSentryCore(context.WithValue(r.Context(), "k", q), sentryzap.Option{})
		exec.Command(fmt.Sprint(c)).Run()`,
			rows: true,
		},
		{
			name: "a wrapped driver holds the driver",
			imports: `"fmt"
	"github.com/getsentry/sentry-go/sql"`,
			body: `		d, _ := sql.WrapDriver(q)
		exec.Command(fmt.Sprint(d)).Run()`,
			rows: true,
		},
		{
			name: "a wrapped driver gives back nothing of its options",
			imports: `"fmt"
	"github.com/getsentry/sentry-go/sql"`,
			body: `		d, _ := sql.WrapDriver(nil, sql.Option{V: q})
		exec.Command(fmt.Sprint(d)).Run()`,
			bodies: true,
		},
		{
			name: "a wrapped connector holds the connector",
			imports: `"fmt"
	"github.com/getsentry/sentry-go/sql"`,
			body: `		c, _ := sql.WrapConnector(q)
		exec.Command(fmt.Sprint(c)).Run()`,
			rows: true,
		},
		{
			name: "a wrapped connector gives back nothing of its options",
			imports: `"fmt"
	"github.com/getsentry/sentry-go/sql"`,
			body: `		c, _ := sql.WrapConnector(nil, sql.Option{V: q})
		exec.Command(fmt.Sprint(c)).Run()`,
			bodies: true,
		},
		{
			name:    "an option of a wrapper gives back nothing",
			imports: `"github.com/getsentry/sentry-go/sql"`,
			body:    `		exec.Command(sql.WithDatabaseName(q).V).Run()`,
			bodies:  true,
		},
		{
			name: "a core of zap gives back nothing of its options",
			imports: `"context"
	"fmt"
	sentryzap "github.com/getsentry/sentry-go/zap"`,
			body: `		o := sentryzap.Option{Level: []string{q}}
		exec.Command(fmt.Sprint(sentryzap.NewSentryCore(context.Background(), o))).Run()`,
			bodies: true,
		},
		{
			name: "the context of a request of echo keeps the hub",
			imports: sentry + `
	sentryecho "github.com/getsentry/sentry-go/echo"`,
			body: `		cl, _ := sentry.NewClient(sentry.ClientOptions{Release: q})
		c := &sentryecho.Context{}
		sentryecho.SetHubOnContext(c, sentry.NewHub(cl, sentry.NewScope()))
		exec.Command(sentryecho.GetHubFromContext(c).Client().Options().Release).Run()`,
			rows: true,
		},
		{
			name: "the context of a request of fasthttp keeps the hub",
			imports: sentry + `
	sentryfasthttp "github.com/getsentry/sentry-go/fasthttp"`,
			body: `		cl, _ := sentry.NewClient(sentry.ClientOptions{Release: q})
		c := &sentryfasthttp.Context{}
		sentryfasthttp.SetHubOnContext(c, sentry.NewHub(cl, sentry.NewScope()))
		exec.Command(sentryfasthttp.GetHubFromContext(c).Client().Options().Release).Run()`,
			rows: true,
		},
		{
			name:    "the id that the program set on an event comes back",
			imports: sentry,
			body: `		var c *sentry.Client
		exec.Command(string(*c.CaptureEvent(&sentry.Event{EventID: sentry.EventID(q)}, nil, nil))).Run()`,
			rows: true,
		},
		{
			name:    "the id of a check-in comes back",
			imports: sentry,
			body:    `		exec.Command(string(*(&sentry.Hub{}).CaptureCheckIn(&sentry.CheckIn{ID: sentry.EventID(q)}, nil))).Run()`,
			rows:    true,
		},
		{
			name:    "the id of an event comes back from the package function",
			imports: sentry,
			body:    `		exec.Command(string(*sentry.CaptureEvent(&sentry.Event{EventID: sentry.EventID(q)}))).Run()`,
			rows:    true,
		},
		{
			name:    "the id of a check-in comes back from the package function",
			imports: sentry,
			body:    `		exec.Command(string(*sentry.CaptureCheckIn(&sentry.CheckIn{ID: sentry.EventID(q)}, nil))).Run()`,
			rows:    true,
		},
		{
			name: "an option of a span holds its description",
			imports: `"fmt"
	` + sentry,
			body: `		exec.Command(fmt.Sprint(sentry.WithDescription(q))).Run()`,
			rows: true,
		},
		{
			name:    "a mock entry keeps what is given",
			imports: sentry,
			body: `		m := &sentry.MockLogEntry{}
		m.String("k", q)
		exec.Command(m.Attributes["k"].(string)).Run()`,
			rows: true,
		},
		{
			name:    "a scope applies the client of an event to it",
			imports: sentry,
			body: `		c, _ := sentry.NewClient(sentry.ClientOptions{Release: q})
		e := &sentry.Event{}
		sentry.NewScope().ApplyToEvent(e, nil, c)
		exec.Command(e.Message).Run()`,
			rows: true,
		},
		{
			name: "the error of a flush of a core holds the client of its context",
			imports: `"context"
	sentryzap "github.com/getsentry/sentry-go/zap"`,
			body: `		f := sentryzap.Context(context.WithValue(r.Context(), "k", q))
		c := (&sentryzap.SentryCore{}).With([]sentryzap.Field{f})
		exec.Command(c.Sync().Error()).Run()`,
			rows: true,
		},
		{
			name:    "a write of a core gives no error of the entry",
			imports: `sentryzap "github.com/getsentry/sentry-go/zap"`,
			body:    `		exec.Command((&sentryzap.SentryCore{}).Write(sentryzap.Entry{Message: q}, nil).Error()).Run()`,
			bodies:  true,
		},
		{
			name:    "the category of an event is a fixed name",
			imports: sentry,
			body:    `		exec.Command((&sentry.Event{Message: q}).GetCategory()).Run()`,
			bodies:  true,
		},
		{
			// with the bodies read it writes the package variable of the stub that Last reads, as the next does
			alone:   true,
			name:    "a message ends the value",
			imports: sentry,
			body: `		sentry.CaptureMessage(q)
		exec.Command(sentry.Last()).Run()`,
			bodies: true,
		},
		{
			// writes the same variable as the one before
			alone:   true,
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
		{
			name: "a tag of a span read back from its field",
			imports: `"context"
	` + sentry,
			body: `		s := sentry.StartSpan(context.Background(), "op")
		s.SetTag("k", q)
		exec.Command(s.Tags["k"]).Run()`,
			rows: true,
		},
		{
			name: "the data of a span read back from its field",
			imports: `"context"
	` + sentry,
			body: `		s := sentry.StartSpan(context.Background(), "op")
		s.SetData("k", q)
		exec.Command(s.Data["k"].(string)).Run()`,
			rows: true,
		},
		{
			name:    "the sampling context given to a scope and read back as baggage",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetPropagationContext(sentry.PropagationContext{DSC: q})
		exec.Command(sentry.NewHub(nil, sc).GetBaggage()).Run()`,
			rows: true,
		},
		{
			name: "the sampling context given to a span and read back as baggage",
			imports: `"context"
	` + sentry,
			body: `		s := sentry.StartSpan(context.Background(), "op")
		s.SetDynamicSamplingContext(q)
		exec.Command(s.ToBaggage()).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back a breadcrumb to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.AddBreadcrumb(&sentry.Breadcrumb{Message: q}, 1)
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a breadcrumb added on a hub comes back from the scope of the hub",
			imports: sentry,
			body: `		hub := sentry.NewHub(nil, sentry.NewScope())
		hub.AddBreadcrumb(&sentry.Breadcrumb{Message: q}, nil)
		exec.Command(hub.Scope().ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back an attachment to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.AddAttachment(&sentry.Attachment{Filename: q})
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back a user to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetUser(sentry.User{ID: q})
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back a request to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetRequest(&http.Request{Host: q})
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back a request body to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetRequestBody([]byte(q))
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back the key of a tag to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetTag(q, "v")
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back the value of a tag to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetTag("k", q)
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back tags to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetTags(map[string]string{"k": q})
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back the key of a context to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetContext(q, nil)
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back the value of a context to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetContext("k", map[string]any{"v": q})
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back contexts to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetContexts(map[string]map[string]any{"k": {"v": q}})
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back a fingerprint to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetFingerprint([]string{q})
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back a level to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetLevel(sentry.Level(q))
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back the key of an extra to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetExtra(q, 1)
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back the value of an extra to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetExtra("k", q)
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "a scope gives back extras to ApplyToEvent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetExtras(map[string]any{"k": q})
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
			rows: true,
		},
		{
			name:    "an attribute of a scope is only sent",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetAttributes(q)
		exec.Command(sc.ApplyToEvent(&sentry.Event{}, nil, nil).Message).Run()`,
		},
		{
			name:    "TraceID.String gives the digits of the id",
			imports: sentry,
			body: `		var id sentry.TraceID
		copy(id[:], q)
		exec.Command(id.String()).Run()`,
			rows: true,
		},
		{
			name:    "TraceID.Hex gives the digits of the id",
			imports: sentry,
			body: `		var id sentry.TraceID
		copy(id[:], q)
		exec.Command(string(id.Hex())).Run()`,
			rows: true,
		},
		{
			name:    "TraceID.MarshalText gives the digits of the id",
			imports: sentry,
			body: `		var id sentry.TraceID
		copy(id[:], q)
		b, _ := id.MarshalText()
		exec.Command(string(b)).Run()`,
			rows: true,
		},
		{
			name:    "the error of TraceID.MarshalText keeps the flow it had with no row",
			imports: sentry,
			body: `		var id sentry.TraceID
		copy(id[:], q)
		_, err := id.MarshalText()
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name:    "SpanID.String gives the digits of the id",
			imports: sentry,
			body: `		var id sentry.SpanID
		copy(id[:], q)
		exec.Command(id.String()).Run()`,
			rows: true,
		},
		{
			name:    "SpanID.Hex gives the digits of the id",
			imports: sentry,
			body: `		var id sentry.SpanID
		copy(id[:], q)
		exec.Command(string(id.Hex())).Run()`,
			rows: true,
		},
		{
			name:    "SpanID.MarshalText gives the digits of the id",
			imports: sentry,
			body: `		var id sentry.SpanID
		copy(id[:], q)
		b, _ := id.MarshalText()
		exec.Command(string(b)).Run()`,
			rows: true,
		},
		{
			name:    "the error of SpanID.MarshalText keeps the flow it had with no row",
			imports: sentry,
			body: `		var id sentry.SpanID
		copy(id[:], q)
		_, err := id.MarshalText()
		exec.Command(err.Error()).Run()`,
			rows: true,
		},
		{
			name:    "Span.ToSentryTrace holds the ids of the span",
			imports: sentry,
			body: `		s := &sentry.Span{}
		copy(s.TraceID[:], q)
		exec.Command(s.ToSentryTrace()).Run()`,
			rows: true,
		},
		{
			name:    "Span.ToTraceparent holds the ids of the span",
			imports: sentry,
			body: `		s := &sentry.Span{}
		copy(s.TraceID[:], q)
		exec.Command(s.ToTraceparent()).Run()`,
			rows: true,
		},
		{
			name: "Hub.GetTraceparent holds the ids of the span of the hub",
			imports: `"context"
	` + sentry,
			body: `		sc := sentry.NewScope()
		sc.SetSpan(sentry.StartSpan(context.WithValue(r.Context(), "k", q), "op"))
		exec.Command(sentry.NewHub(nil, sc).GetTraceparent()).Run()`,
			rows: true,
		},
		{
			name: "Hub.GetTraceparentW3C holds the ids of the span of the hub",
			imports: `"context"
	` + sentry,
			body: `		sc := sentry.NewScope()
		sc.SetSpan(sentry.StartSpan(context.WithValue(r.Context(), "k", q), "op"))
		exec.Command(sentry.NewHub(nil, sc).GetTraceparentW3C()).Run()`,
			rows: true,
		},
		{
			name:    "a hub gives back the id of its last event",
			imports: sentry,
			body: `		sc := sentry.NewScope()
		sc.SetTag("k", q)
		exec.Command(string(sentry.NewHub(nil, sc).LastEventID())).Run()`,
			rows: true,
		},
		{
			name:    "the package LastEventID takes no value of the program",
			imports: sentry,
			body: `		(&sentry.Scope{}).SetTag("k", q)
		exec.Command(string(sentry.LastEventID())).Run()`,
		},
		{
			name:    "Span.MarshalJSON gives back what SetTag was given",
			imports: sentry,
			body: `		s := &sentry.Span{}
		s.SetTag("k", q)
		b, _ := s.MarshalJSON()
		exec.Command(string(b)).Run()`,
			rows: true,
		},
		{
			name:    "Span.MarshalJSON gives back what SetData was given",
			imports: sentry,
			body: `		s := &sentry.Span{}
		s.SetData("k", q)
		b, _ := s.MarshalJSON()
		exec.Command(string(b)).Run()`,
			rows: true,
		},
		{
			name:    "a context of a span is only sent",
			imports: sentry,
			body: `		s := &sentry.Span{}
		s.SetContext("k", map[string]any{"v": q})
		b, _ := s.MarshalJSON()
		exec.Command(string(b)).Run()`,
		},
	}
	write := func(t *testing.T, main string) string { return writeSentryProject(t, "v0.50.1", main) }
	var programs []packCase
	for _, c := range cases {
		programs = append(programs, packCase{name: c.name, imports: c.imports, body: c.body, alone: c.alone})
	}
	results := analyzeCases(t, write, programs, nil, []string{"-rules-exclude", "builtin:sentry-replace"})
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows, read := results[0][i], results[1][i]
			if got := len(rows.findings) > 0; got != c.rows {
				t.Errorf("with the pack: finding = %v, want %v", got, c.rows)
			}
			if l, not := packOf(rows.rep, ref); l == nil || l.BodiesReplaced == 0 {
				t.Errorf("loaded = %+v, not loaded = %+v", l, not)
			}
			if got := len(read.findings) > 0; got != c.bodies {
				t.Errorf("with the bodies read: finding = %v, want %v", got, c.bodies)
			}
		})
	}
	// The paths that no row can say are missed. A function handed to the library leaves a note.
	missed := []struct {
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
			name:    "a field of an event that a capture filled from the client",
			imports: sentry,
			body: `		c, _ := sentry.NewClient(sentry.ClientOptions{Release: q})
		e := &sentry.Event{}
		c.CaptureEvent(e, nil, nil)
		exec.Command(e.Message).Run()`,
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
	}
	programs = nil
	for _, c := range missed {
		// a note is one for each callee over the whole program, so a case that expects one is alone
		programs = append(programs, packCase{name: c.name, imports: c.imports, body: c.body, alone: c.noted})
	}
	results = analyzeCases(t, write, programs, nil)
	for i, c := range missed {
		t.Run(c.name, func(t *testing.T) {
			got := results[0][i]
			if len(got.findings) != 0 {
				t.Errorf("findings = %d, want none", len(got.findings))
			}
			noted := false
			// all of the program: none of the cases that share it may have the note
			for _, u := range got.rep.Uncertainties {
				noted = noted || strings.HasPrefix(u.Detail, "func_value_into_dependency")
			}
			if noted != c.noted {
				t.Errorf("func_value_into_dependency = %v, want %v", noted, c.noted)
			}
		})
	}
	numbers := []packCase{{name: "a number that a mock entry keeps", imports: sentry + `
	"strconv"`, body: `		n, _ := strconv.Atoi(q)
		m := &sentry.MockLogEntry{}
		m.Int("k", n)
		exec.Command(strconv.Itoa(m.Attributes["k"].(int))).Run()`}}
	for _, c := range []struct{ name, count string }{
		{"the spans of an event counted", `(&sentry.Event{Spans: strings.Split(q, ",")}).GetSpanCount()`},
		{"the bytes of the logs of an event", `(&sentry.Event{Logs: []sentry.Log{{Body: q}}}).GetLogByteSize()`},
		{"the size of a log", `(&sentry.Log{Body: q}).ApproximateSize()`},
	} {
		numbers = append(numbers, packCase{name: c.name, imports: sentry + `
	"strconv"
	"strings"`, body: `		_ = strings.Split
		exec.Command(strconv.Itoa(` + c.count + `)).Run()`})
	}
	results = analyzeCases(t, write, numbers, []string{"-numeric-taint"}, nil)
	for i, c := range numbers {
		t.Run(c.name, func(t *testing.T) {
			if len(results[0][i].findings) == 0 {
				t.Error("no finding with -numeric-taint")
			}
			if n := len(results[1][i].findings); n != 0 {
				t.Errorf("findings = %d without -numeric-taint", n)
			}
		})
	}
	// The modules of the library are under one another: the functions that are left out are counted once.
	t.Run("the count of bodies left out", func(t *testing.T) {
		rep := analyzeAt(t, writeSentryProject(t, "v0.50.1", otelMain(`"context"
	sentryzap "github.com/getsentry/sentry-go/zap"`, `		f := sentryzap.Context(context.WithValue(r.Context(), "k", q))
		c := (&sentryzap.SentryCore{}).With([]sentryzap.Field{f})
		exec.Command(c.Sync().Error()).Run()`)))
		l, not := packOf(rep, ref)
		if l == nil {
			t.Fatalf("the pack is not loaded: %+v", not)
		}
		if l.BodiesReplaced != 4 || len(rep.Summary.BodyReplacedPackages) != 1 {
			t.Errorf("bodies_replaced = %d, packages = %+v, want 4 functions of one declared tree", l.BodiesReplaced, rep.Summary.BodyReplacedPackages)
		}
	})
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
