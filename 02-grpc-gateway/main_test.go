package main

import (
	"context"
	"testing"

	pb "example.com/hello/gen/hello/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSayHello(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		code       codes.Code
	}{
		{"Маша", "Привет, Маша!", codes.OK},
		{"  Маша  ", "Привет, Маша!", codes.OK},
		{"", "", codes.InvalidArgument},
		{"  ", "", codes.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := (server{}).SayHello(context.Background(), &pb.SayHelloRequest{Name: tc.name})
			if status.Code(err) != tc.code || got.GetMessage() != tc.want {
				t.Fatalf("got %q, err=%v; want %q, code=%v", got.GetMessage(), err, tc.want, tc.code)
			}
		})
	}
}
