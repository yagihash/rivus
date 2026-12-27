package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The fixed cases of the streams of the pack of gRPC (internal/packs/models/go-grpc.yaml). The library is a stub module that a
// replace points to, with the names, signatures and bodies of the generic stream interfaces of grpc v1.86.0
// (stream_interfaces.go). The generated code is what protoc-gen-go-grpc 1.5 and later writes (the handler takes the generic
// interface), and before it (the handler takes an interface of the project, whose Recv calls RecvMsg).

const grpcStreamStub = `package grpc

import "context"

type ServerStream interface {
	Context() context.Context
	RecvMsg(m any) error
	SendMsg(m any) error
}

type ClientStream interface {
	Context() context.Context
	RecvMsg(m any) error
	SendMsg(m any) error
}

type Server struct{}

func NewServer() *Server { return &Server{} }

type ServerStreamingServer[Res any] interface {
	Send(*Res) error
	ServerStream
}

type ClientStreamingServer[Req any, Res any] interface {
	Recv() (*Req, error)
	SendAndClose(*Res) error
	ServerStream
}

type BidiStreamingServer[Req any, Res any] interface {
	Recv() (*Req, error)
	Send(*Res) error
	ServerStream
}

type ServerStreamingClient[Res any] interface {
	Recv() (*Res, error)
	ClientStream
}

type ClientStreamingClient[Req any, Res any] interface {
	Send(*Req) error
	CloseAndRecv() (*Res, error)
	ClientStream
}

type BidiStreamingClient[Req any, Res any] interface {
	Send(*Req) error
	Recv() (*Res, error)
	ClientStream
}

type GenericServerStream[Req any, Res any] struct{ ServerStream }

func (x *GenericServerStream[Req, Res]) Recv() (*Req, error) {
	m := new(Req)
	if err := x.ServerStream.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (x *GenericServerStream[Req, Res]) Send(m *Res) error { return x.ServerStream.SendMsg(m) }

func (x *GenericServerStream[Req, Res]) SendAndClose(m *Res) error { return x.ServerStream.SendMsg(m) }
`

const grpcNewGenerated = `package pb

import "google.golang.org/grpc"

type Msg struct{ Name string }

func (m *Msg) GetName() string {
	if m != nil {
		return m.Name
	}
	return ""
}

type SvcServer interface {
	List(*Msg, grpc.ServerStreamingServer[Msg]) error
	Upload(grpc.ClientStreamingServer[Msg, Msg]) error
	Chat(grpc.BidiStreamingServer[Msg, Msg]) error
	mustEmbedUnimplementedSvcServer()
}

type UnimplementedSvcServer struct{}

func (UnimplementedSvcServer) List(*Msg, grpc.ServerStreamingServer[Msg]) error { return nil }
func (UnimplementedSvcServer) Upload(grpc.ClientStreamingServer[Msg, Msg]) error { return nil }
func (UnimplementedSvcServer) Chat(grpc.BidiStreamingServer[Msg, Msg]) error    { return nil }
func (UnimplementedSvcServer) mustEmbedUnimplementedSvcServer()                 {}

func RegisterSvcServer(s *grpc.Server, srv SvcServer) {}

func ChatHandler(srv any, stream grpc.ServerStream) error {
	return srv.(SvcServer).Chat(&grpc.GenericServerStream[Msg, Msg]{ServerStream: stream})
}
`

const grpcOldGenerated = `package pb

import "google.golang.org/grpc"

type Msg struct{ Name string }

type Svc_ChatServer interface {
	Send(*Msg) error
	Recv() (*Msg, error)
	grpc.ServerStream
}

type svcChatServer struct{ grpc.ServerStream }

func (x *svcChatServer) Send(m *Msg) error { return x.ServerStream.SendMsg(m) }

func (x *svcChatServer) Recv() (*Msg, error) {
	m := new(Msg)
	if err := x.ServerStream.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

type SvcServer interface {
	Chat(Svc_ChatServer) error
	mustEmbedUnimplementedSvcServer()
}

type UnimplementedSvcServer struct{}

func (UnimplementedSvcServer) Chat(Svc_ChatServer) error         { return nil }
func (UnimplementedSvcServer) mustEmbedUnimplementedSvcServer() {}

// stands for the server, which calls the handler of the ServiceDesc with its stream
func RegisterSvcServer(s *grpc.Server, srv SvcServer) { _ = chatHandler(srv, nil) }

func chatHandler(srv any, stream grpc.ServerStream) error {
	return srv.(SvcServer).Chat(&svcChatServer{stream})
}
`

// analyzeGRPC analyzes a program whose service has the handlers of methods, and returns the sources of its findings as
// their symbols, sorted.
func analyzeGRPC(t *testing.T, generated, methods string) []string {
	t.Helper()
	imports := "\t\"os/exec\"\n"
	for path, use := range map[string]string{"context": "context.", "io": "io."} {
		if strings.Contains(methods, use) {
			imports += "\t\"" + path + "\"\n"
		}
	}
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"grpc/go.mod":    "module google.golang.org/grpc\n\ngo 1.24\n",
		"grpc/stream.go": grpcStreamStub,
		"app/go.mod": "module example.com/app\n\ngo 1.26\n\nrequire google.golang.org/grpc v1.86.0\n\n" +
			"replace google.golang.org/grpc => ../grpc\n",
		"app/pb/pb.go": generated,
		"app/main.go": "package main\n\nimport (\n" + imports + "\n\t\"example.com/app/pb\"\n\t\"google.golang.org/grpc\"\n)\n\n" +
			"type srv struct{ pb.UnimplementedSvcServer }\n\nfunc run(s string) { _ = exec.Command(s).Run() }\n\n" + methods +
			"\nfunc main() { pb.RegisterSvcServer(grpc.NewServer(), &srv{}) }\n",
	})
	// the stub stands for a library that is a dependency; a directory that a replace points to is otherwise the project
	cmd := exec.Command(binary, "analyze", "-C", filepath.Join(root, "app"), "-dep-dir", "../grpc")
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 { // 1: findings
			t.Fatalf("%v\n%s", err, stderr.String())
		}
	}
	var res struct {
		Findings []struct {
			Source struct {
				Symbol string `json:"symbol"`
			} `json:"source"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(stdout.String()), &res); err != nil {
		t.Fatalf("%v\n%s\n%s", err, stdout.String(), stderr.String())
	}
	var out []string
	for _, f := range res.Findings {
		out = append(out, f.Source.Symbol)
	}
	slices.Sort(out)
	return out
}

func TestGRPCPackStreams(t *testing.T) {
	t.Parallel()
	const (
		client = "grpc.ClientStreamingServer["
		bidi   = "grpc.BidiStreamingServer["
		old    = "(google.golang.org/grpc.ServerStream).RecvMsg"
	)
	for _, c := range []struct {
		name, generated, methods string
		findings                 int
		source                   string // part of the source's symbol, when findings is not 0
	}{
		{"server stream: the request", grpcNewGenerated,
			`func (s *srv) List(req *pb.Msg, st grpc.ServerStreamingServer[pb.Msg]) error { run(req.Name); return nil }`, 1, "List"},
		{"client stream", grpcNewGenerated,
			`func (s *srv) Upload(st grpc.ClientStreamingServer[pb.Msg, pb.Msg]) error { m, _ := st.Recv(); run(m.Name); return nil }`, 1, client},
		{"bidi stream", grpcNewGenerated,
			`func (s *srv) Chat(st grpc.BidiStreamingServer[pb.Msg, pb.Msg]) error { m, _ := st.Recv(); run(m.Name); return nil }`, 1, bidi},
		{"the older generated code, once", grpcOldGenerated,
			`func (s *srv) Chat(st pb.Svc_ChatServer) error { m, _ := st.Recv(); run(m.Name); return nil }`, 1, old},
		// A known limit: the message is nil in the branch of io.EOF, and what is read from it is reported all the same.
		{"limit: read in the branch of io.EOF", grpcNewGenerated,
			`func (s *srv) Chat(st grpc.BidiStreamingServer[pb.Msg, pb.Msg]) error {
	req, err := st.Recv()
	if err == io.EOF {
		run(req.GetName())
	}
	return nil
}`, 1, bidi},
		{"a message the program sends", grpcNewGenerated,
			`func (s *srv) Chat(st grpc.BidiStreamingServer[pb.Msg, pb.Msg]) error {
	m := &pb.Msg{Name: "ls"}
	_ = st.Send(m)
	run(m.Name)
	return nil
}
func (s *srv) Upload(st grpc.ClientStreamingServer[pb.Msg, pb.Msg]) error {
	m := &pb.Msg{Name: "ls"}
	_ = st.SendAndClose(m)
	run(m.Name)
	return nil
}`, 0, ""},
		{"a response the program receives as a client", grpcNewGenerated,
			`func list(st grpc.ServerStreamingClient[pb.Msg])            { m, _ := st.Recv(); run(m.Name) }
func upload(st grpc.ClientStreamingClient[pb.Msg, pb.Msg]) { m, _ := st.CloseAndRecv(); run(m.Name) }
func chat(st grpc.BidiStreamingClient[pb.Msg, pb.Msg])     { m, _ := st.Recv(); run(m.Name) }`, 0, ""},
		{"the context of a stream", grpcNewGenerated,
			`func key(ctx context.Context) string { s, _ := ctx.Value("k").(string); return s }
func (s *srv) Upload(st grpc.ClientStreamingServer[pb.Msg, pb.Msg]) error { run(key(st.Context())); return nil }
func (s *srv) Chat(st grpc.BidiStreamingServer[pb.Msg, pb.Msg]) error     { run(key(st.Context())); return nil }`, 0, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := analyzeGRPC(t, c.generated, c.methods)
			if len(got) != c.findings {
				t.Fatalf("sources %q, want %d findings", got, c.findings)
			}
			if c.findings > 0 && !strings.Contains(got[0], c.source) {
				t.Errorf("source %q, want %q", got[0], c.source)
			}
		})
	}
}
