package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestShutdown(t *testing.T) {
	for _, tt := range []struct {
		name    string
		timeout time.Duration
		wantErr error
	}{
		{"finish active request", 2 * time.Second, nil},
		{"force close after deadline", 50 * time.Millisecond, context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			ctx, stop := context.WithCancel(t.Context())
			defer stop()

			shuttingDown := make(chan struct{})
			server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				stop() // Simulate SIGTERM while this request is in flight.
				if tt.wantErr != nil {
					<-r.Context().Done()
					return
				}
				<-shuttingDown
				w.WriteHeader(http.StatusNoContent)
			})}
			server.RegisterOnShutdown(func() { close(shuttingDown) })
			done := make(chan error, 1)
			go func() { done <- serve(ctx, server, listener, tt.timeout) }()

			client := &http.Client{Timeout: 4 * time.Second}
			resp, err := client.Get("http://" + listener.Addr().String())
			if resp != nil {
				resp.Body.Close()
			}
			if tt.wantErr == nil {
				if err != nil {
					t.Fatal(err)
				}
				if resp.StatusCode != http.StatusNoContent {
					t.Fatalf("unexpected status: %d", resp.StatusCode)
				}
			} else if err == nil || errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("expected server to close the connection, got %v", err)
			}
			if err := <-done; !errors.Is(err, tt.wantErr) {
				t.Fatalf("serve: got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
