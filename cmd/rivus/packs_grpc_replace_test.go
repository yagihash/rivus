package main

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/packs"
)

// writeGRPCProject is a program that vendors a stub of the gRPC module, with a service as protoc-gen-go-grpc writes it. Serve
// of the stub calls the handlers that were registered, as the real one does; the bodies of the other packages do the opposite
// of what the shipped rows say, so a finding tells whether the rows or the bodies were used.
func writeGRPCProject(t *testing.T, version, imports, methods, rest string) string {
	t.Helper()
	root := t.TempDir()
	const (
		g = "google.golang.org/grpc"
		v = "vendor/" + g
	)
	writeTree(t, root, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.21\n\nrequire " + g + " " + version + "\n",
		"vendor/modules.txt": "# " + g + " " + version + "\n## explicit; go 1.21\n" +
			g + "\n" + g + "/credentials\n" + g + "/metadata\n" + g + "/resolver\n" + g + "/status\n",
		v + "/server.go": `package grpc

import (
	"context"
	"errors"
	"fmt"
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

type ClientConn struct{}

func (c *ClientConn) Invoke(ctx context.Context, method string, in, out any) error {
	return errors.New(fmt.Sprint(in))
}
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

type EchoClient struct{ CC *grpc.ClientConn }

func (c EchoClient) Say(ctx context.Context, in *Note) (*Note, error) {
	out := new(Note)
	if err := c.CC.Invoke(ctx, "/Echo/Say", in, out); err != nil {
		return nil, err
	}
	return out, nil
}
`,
		"main.go": `package main

import (
	"context"
	"os/exec"

	"google.golang.org/grpc"
	"example.com/app/pb"
` + imports + `
)

type server struct{ pb.UnimplementedEchoServer }

` + methods + `

func main() {
	s := grpc.NewServer()
	pb.RegisterEchoServer(s, &server{})
	s.Serve()
` + rest + `
}

var (
	_ = context.Background
	_ = exec.Command
)
`,
	})
	return root
}

// The shipped gRPC pack stands for the bodies of the packages under google.golang.org/grpc at the checked versions. The package
// grpc itself is read, so what a handler is given and what it reads from a stream are still found.
func TestGRPCReplacementPack(t *testing.T) {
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
	cases := []struct {
		name, imports, methods, rest string
		// whether there is a finding with the pack, and with the bodies read
		rows, bodies bool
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
		{
			// The answer is the server's: that it quotes what was sent is not said by the rows.
			name:    "the error of a call does not hold what was sent",
			imports: `"net/http"`,
			methods: noSay + noChat,
			rest: `	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, err := pb.EchoClient{CC: &grpc.ClientConn{}}.Say(r.Context(), &pb.Note{Text: r.URL.Query().Get("q")})
		if err != nil {
			exec.Command(err.Error()).Run()
		}
	})`,
			bodies: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := writeGRPCProject(t, "v1.86.0", c.imports, c.methods, c.rest)
			rep := analyzeAt(t, dir)
			if got := len(rep.Findings) > 0; got != c.rows {
				t.Errorf("with the pack: finding = %v, want %v", got, c.rows)
			}
			if l, not := packOf(rep, core); l == nil {
				t.Errorf("%s: not loaded = %+v", core, not)
			}
			read := analyzeAt(t, dir, "-rules-exclude", "builtin:grpc-replace")
			if got := len(read.Findings) > 0; got != c.bodies {
				t.Errorf("with the bodies read: finding = %v, want %v", got, c.bodies)
			}
		})
	}
	// Outside the checked versions the bodies are read.
	for _, version := range []string{"v1.33.1", "v1.86.1"} {
		t.Run(version, func(t *testing.T) {
			methods := inSay(`	exec.Command(status.Error(3, in.GetText()).Error()).Run()`)
			rep := analyzeAt(t, writeGRPCProject(t, version, `"google.golang.org/grpc/status"`, methods, ""))
			if len(rep.Findings) != 0 {
				t.Errorf("findings = %d, want the body that drops the value", len(rep.Findings))
			}
			if l, not := packOf(rep, core); l != nil || not == nil || not.Reason != packs.VersionOutsideVerified {
				t.Errorf("%s: loaded = %+v, not loaded = %+v", core, l, not)
			}
		})
	}
}
