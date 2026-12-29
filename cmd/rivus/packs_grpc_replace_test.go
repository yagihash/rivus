package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/packs"
)

// writeGRPCProject is a program that vendors a stub of the gRPC module, with a service as protoc-gen-go-grpc writes it. Serve
// of the stub calls the handlers that were registered, and a call of a client the interceptor, the stats handler and the codec,
// as the real ones do; the bodies of the other packages do the opposite of what the shipped rows say, so a finding tells
// whether the rows or the bodies were used.
func writeGRPCProject(t *testing.T, version, main string) string {
	t.Helper()
	root := t.TempDir()
	const (
		g = "google.golang.org/grpc"
		v = "vendor/" + g
	)
	writeTree(t, root, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.21\n\nrequire " + g + " " + version + "\n",
		"vendor/modules.txt": "# " + g + " " + version + "\n## explicit; go 1.21\n" +
			g + "\n" + g + "/credentials\n" + g + "/encoding\n" + g + "/internal/stats\n" + g + "/metadata\n" +
			g + "/resolver\n" + g + "/stats\n" + g + "/status\n",
		v + "/server.go": `package grpc

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc/encoding"
	istats "google.golang.org/grpc/internal/stats"
	"google.golang.org/grpc/stats"
)

type ServerStream interface {
	Context() context.Context
	RecvMsg(m any) error
}

type serverStream struct{}

func (serverStream) Context() context.Context { return context.Background() }
func (serverStream) RecvMsg(m any) error      { return nil }

type StreamDesc struct {
	Handler func(srv any, stream ServerStream) error
}

type ServiceDesc struct{ Streams []StreamDesc }

type Server struct {
	desc *ServiceDesc
	impl any
}

func NewServer() *Server                                  { return &Server{} }
func (s *Server) RegisterService(d *ServiceDesc, impl any) { s.desc, s.impl = d, impl }
func (s *Server) Serve() {
	for _, st := range s.desc.Streams {
		_ = st.Handler(s.impl, serverStream{})
	}
}

type UnaryClientInterceptor func(ctx context.Context, req any)

type ClientConn struct {
	interceptor UnaryClientInterceptor
	handlers    []stats.Handler
	handler     stats.Handler
}

type DialOption func(*ClientConn)

func WithUnaryInterceptor(f UnaryClientInterceptor) DialOption {
	return func(c *ClientConn) { c.interceptor = f }
}

func WithStatsHandler(h stats.Handler) DialOption {
	return func(c *ClientConn) { c.handlers = append(c.handlers, h) }
}

func NewClient(opts ...DialOption) *ClientConn {
	c := &ClientConn{}
	for _, o := range opts {
		o(c)
	}
	c.handler = istats.NewCombinedHandler(c.handlers...)
	return c
}

type ClientConnInterface interface {
	Invoke(ctx context.Context, method string, in, out any) error
}

func (c *ClientConn) Invoke(ctx context.Context, method string, in, out any) error {
	if c.interceptor != nil {
		c.interceptor(ctx, in)
	}
	if c.handler != nil {
		c.handler.HandleRPC(in)
	}
	if codec := encoding.GetCodec("x"); codec != nil {
		_, _ = codec.Marshal(in)
	}
	return errors.New(fmt.Sprint(in))
}
`,
		v + "/encoding/encoding.go": `package encoding

type Codec interface {
	Marshal(v any) ([]byte, error)
}

var codecs = map[string]Codec{}

func RegisterCodec(c Codec)        { codecs["x"] = c }
func GetCodec(name string) Codec { return codecs[name] }
`,
		v + "/stats/stats.go": `package stats

type Handler interface{ HandleRPC(payload any) }
`,
		v + "/internal/stats/stats.go": `package stats

import "google.golang.org/grpc/stats"

type combined []stats.Handler

func (c combined) HandleRPC(p any) {
	for _, h := range c {
		h.HandleRPC(p)
	}
}

func NewCombinedHandler(h ...stats.Handler) stats.Handler { return combined(h) }
`,
		v + "/credentials/credentials.go": `package credentials

import "context"

type RequestInfo struct{}

func NewContextWithRequestInfo(ctx context.Context, ri RequestInfo) context.Context {
	return context.Background()
}
`,
		v + "/metadata/metadata.go": `package metadata

import "context"

type MD map[string][]string

func (md MD) Get(k string) []string { return nil }

func FromIncomingContext(ctx context.Context) (MD, bool) { return MD{}, true }
`,
		v + "/resolver/map.go": `package resolver

type Address struct{ Addr string }

type AddressMapV2 struct{}

func NewAddressMapV2() *AddressMapV2                  { return &AddressMapV2{} }
func (m *AddressMapV2) Set(a Address, value string)   {}
func (m *AddressMapV2) Get(a Address) (string, bool)  { return "", true }
`,
		v + "/status/status.go": `package status

type statusError struct{}

func (statusError) Error() string { return "" }

func Error(code int, msg string) error { return statusError{} }
`,
		"pb/pb.go": `package pb

import (
	"context"

	"google.golang.org/grpc"
)

type Note struct{ Text string }

func (n *Note) GetText() string { return n.Text }

type EchoServer interface {
	Say(context.Context, *Note) (*Note, error)
	Chat(Echo_ChatServer) error
	mustEmbedUnimplementedEchoServer()
}

type UnimplementedEchoServer struct{}

func (UnimplementedEchoServer) mustEmbedUnimplementedEchoServer() {}

type Echo_ChatServer interface {
	Recv() (*Note, error)
	grpc.ServerStream
}

type echoChatServer struct{ grpc.ServerStream }

func (x *echoChatServer) Recv() (*Note, error) {
	m := new(Note)
	if err := x.ServerStream.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func chatHandler(srv any, stream grpc.ServerStream) error {
	return srv.(EchoServer).Chat(&echoChatServer{stream})
}

var desc = grpc.ServiceDesc{Streams: []grpc.StreamDesc{{Handler: chatHandler}}}

func RegisterEchoServer(s *grpc.Server, srv EchoServer) { s.RegisterService(&desc, srv) }

type EchoClient struct{ CC grpc.ClientConnInterface }

func (c EchoClient) Say(ctx context.Context, in *Note) (*Note, error) {
	out := new(Note)
	if err := c.CC.Invoke(ctx, "/Echo/Say", in, out); err != nil {
		return nil, err
	}
	return out, nil
}
`,
		"main.go": main,
	})
	return root
}

// grpcProgram is one program of the services of the cases, each a type server%d with the methods that the body of its case
// declares on *server, started from an init that then runs rests[n].
func grpcProgram(version string, rests []string) casesProgram {
	return casesProgram{
		write: func(t *testing.T, main string) string { return writeGRPCProject(t, version, main) },
		file: func(_ *testing.T, n int, c packCase) string {
			server := fmt.Sprintf("server%d", n)
			return `package main

import (
	"context"
	"os/exec"

	"google.golang.org/grpc"
	"example.com/app/pb"
` + c.imports + `
)

type ` + server + ` struct{ pb.UnimplementedEchoServer }

` + strings.ReplaceAll(c.body, "*server)", "*"+server+")") + `

func init() {
	s := grpc.NewServer()
	pb.RegisterEchoServer(s, &` + server + `{})
	s.Serve()
` + rests[n] + `
}

var (
	_ = context.Background
	_ = exec.Command
)
`
		},
		analyze: analyzeAt,
	}
}

// The shipped gRPC pack stands for the bodies of packages under google.golang.org/grpc at the checked versions. The package
// grpc, its registry of codecs and its internal packages are read, so what a handler is given, what it reads from a stream and
// what a client hands to the functions a program registers are still found.
func TestGRPCReplacementPack(t *testing.T) {
	t.Parallel()
	const (
		core = "go/grpc-replace"
		say  = `func (s *server) Say(ctx context.Context, in *pb.Note) (*pb.Note, error) {
%s
	return in, nil
}

`
		noSay  = "func (s *server) Say(ctx context.Context, in *pb.Note) (*pb.Note, error) { return in, nil }\n\n"
		noChat = "func (s *server) Chat(st pb.Echo_ChatServer) error { return nil }\n"
	)
	inSay := func(body string) string { return strings.Replace(say, "%s", body, 1) + noChat }
	inChat := func(body string) string {
		return noSay + "func (s *server) Chat(st pb.Echo_ChatServer) error {\n" + body + "\n\treturn nil\n}\n"
	}
	// a handler of an HTTP request that sends the query with the client of conn
	send := func(conn string) string {
		return `	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = pb.EchoClient{CC: ` + conn + `}.Say(r.Context(), &pb.Note{Text: r.URL.Query().Get("q")})
	})`
	}
	cases := []struct {
		name, imports, methods, rest string
		// whether there is a finding with the pack, and with the bodies read
		rows, bodies bool
		alone        bool
	}{
		{name: "the request of a handler", methods: inSay(`	exec.Command(in.GetText()).Run()`), rows: true, bodies: true},
		{
			name: "what Recv of a stream gives",
			methods: inChat(`	m, _ := st.Recv()
	exec.Command(m.GetText()).Run()`),
			rows: true, bodies: true,
		},
		{
			name: "what RecvMsg of a stream fills",
			methods: inChat(`	m := &pb.Note{}
	_ = st.RecvMsg(m)
	exec.Command(m.GetText()).Run()`),
			rows: true, bodies: true,
		},
		{
			name:    "the metadata of a call",
			imports: `"google.golang.org/grpc/metadata"`,
			methods: inSay(`	md, _ := metadata.FromIncomingContext(ctx)
	exec.Command(md.Get("k")[0]).Run()`),
			rows: true,
		},
		{
			name:    "the text of a status is in its error",
			imports: `"google.golang.org/grpc/status"`,
			methods: inSay(`	exec.Command(status.Error(3, in.GetText()).Error()).Run()`),
			rows:    true,
		},
		{
			name:    "a context made from another holds what that one holds",
			imports: `"google.golang.org/grpc/credentials"`,
			methods: inSay(`	c := credentials.NewContextWithRequestInfo(context.WithValue(ctx, "k", in.GetText()), credentials.RequestInfo{})
	exec.Command(c.Value("k").(string)).Run()`),
			rows: true,
		},
		{
			name:    "a map of addresses gives back what it was given",
			imports: `"google.golang.org/grpc/resolver"`,
			methods: inSay(`	m := resolver.NewAddressMapV2()
	m.Set(resolver.Address{}, in.GetText())
	v, _ := m.Get(resolver.Address{})
	exec.Command(v).Run()`),
			rows: true,
		},
		// The interceptor and the stats handler of a client, the registry of codecs and what Invoke returns are fields and
		// variables of the whole program: what one case registers would be given what another sends.
		{
			name:    "an interceptor of a client is given what is sent",
			imports: `"net/http"`,
			methods: noSay + noChat,
			rest: send(`grpc.NewClient(grpc.WithUnaryInterceptor(func(_ context.Context, req any) {
			exec.Command(req.(*pb.Note).GetText()).Run()
		}))`),
			rows: true, bodies: true, alone: true,
		},
		{
			name:    "a stats handler of a client is given what is sent",
			imports: `"net/http"`,
			methods: noSay + noChat + `
type handler struct{}

func (handler) HandleRPC(p any) { exec.Command(p.(*pb.Note).GetText()).Run() }
`,
			rest: send(`grpc.NewClient(grpc.WithStatsHandler(handler{}))`),
			rows: true, bodies: true, alone: true,
		},
		{
			name: "a registered codec is given what is sent",
			imports: `"net/http"
	"google.golang.org/grpc/encoding"`,
			methods: noSay + noChat + `
type codec struct{}

func (codec) Marshal(v any) ([]byte, error) {
	exec.Command(v.(*pb.Note).GetText()).Run()
	return nil, nil
}
`,
			rest: "	encoding.RegisterCodec(codec{})\n" + send(`&grpc.ClientConn{}`),
			rows: true, bodies: true, alone: true,
		},
		{
			name:    "the error of a call holds what the call puts in it",
			imports: `"net/http"`,
			methods: noSay + noChat,
			rest: `	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, err := pb.EchoClient{CC: &grpc.ClientConn{}}.Say(r.Context(), &pb.Note{Text: r.URL.Query().Get("q")})
		if err != nil {
			exec.Command(err.Error()).Run()
		}
	})`,
			rows: true, bodies: true, alone: true,
		},
	}
	programs := make([]packCase, len(cases))
	rests := make([]string, len(cases))
	for i, c := range cases {
		programs[i] = packCase{name: c.name, imports: c.imports, body: c.methods, alone: c.alone}
		rests[i] = c.rest
	}
	results := analyzeProgramCases(t, grpcProgram("v1.86.0", rests), programs, nil, []string{"-rules-exclude", "builtin:grpc-replace"})
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows, read := results[0][i], results[1][i]
			if got := len(rows.findings) > 0; got != c.rows {
				t.Errorf("with the pack: finding = %v, want %v", got, c.rows)
			}
			if l, not := packOf(rows.rep, core); l == nil {
				t.Errorf("%s: not loaded = %+v", core, not)
			}
			if got := len(read.findings) > 0; got != c.bodies {
				t.Errorf("with the bodies read: finding = %v, want %v", got, c.bodies)
			}
		})
	}
	// Outside the checked versions the bodies are read.
	for _, version := range []string{"v1.33.1", "v1.86.1"} {
		t.Run(version, func(t *testing.T) {
			program := []packCase{{name: version, imports: `"google.golang.org/grpc/status"`, body: inSay(`	exec.Command(status.Error(3, in.GetText()).Error()).Run()`)}}
			rep := analyzeProgramCases(t, grpcProgram(version, []string{""}), program, nil)[0][0].rep
			if len(rep.Findings) != 0 {
				t.Errorf("findings = %d, want the body that drops the value", len(rep.Findings))
			}
			if l, not := packOf(rep, core); l != nil || not == nil || not.Reason != packs.VersionOutsideVerified {
				t.Errorf("%s: loaded = %+v, not loaded = %+v", core, l, not)
			}
		})
	}
}
