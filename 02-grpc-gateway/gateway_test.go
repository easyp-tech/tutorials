package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	pb "example.com/hello/gen/hello/v1"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Проверяем путь через настоящий gRPC-сервер на свободном локальном порту.
func TestGateway(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	pb.RegisterGreeterServiceServer(s, server{})
	defer s.Stop()
	go func() {
		if err := s.Serve(lis); err != nil && err != grpc.ErrServerStopped {
			t.Errorf("serve: %v", err)
		}
	}()

	conn, err := grpc.NewClient(lis.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	mux := runtime.NewServeMux()
	if err := pb.RegisterGreeterServiceHandler(t.Context(), mux, conn); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		title, method, path, body string
		wantStatus, wantCode      int
		wantMessage               string
	}{
		{"body", "POST", "/v1/hello", `{"name":"Маша"}`, 200, 0, "Привет, Маша!"},
		{"path", "GET", "/v1/hello/Go", "", 200, 0, "Привет, Go!"},
		{"escape", "GET", "/v1/hello/%D0%9C%D0%B0%D1%88%D0%B0", "", 200, 0, "Привет, Маша!"},
		{"missing", "POST", "/v1/hello", "{}", 400, 3, "укажите имя"},
		{"spaces", "POST", "/v1/hello", `{"name":"  "}`, 400, 3, "укажите имя"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			req := httptest.NewRequestWithContext(ctx, tc.method, tc.path, strings.NewReader(tc.body))
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			var got struct {
				Code    int
				Message string
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON: %v, response: %s", err, rec.Body)
			}
			if rec.Code != tc.wantStatus || got.Code != tc.wantCode || got.Message != tc.wantMessage {
				t.Fatalf("HTTP %d, body %s; want HTTP %d, code %d, message %q",
					rec.Code, rec.Body, tc.wantStatus, tc.wantCode, tc.wantMessage)
			}
		})
	}
}
