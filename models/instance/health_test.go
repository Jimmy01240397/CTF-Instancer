package instance

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func testPort(t *testing.T, address string) uint16 {
	t.Helper()
	_, portText, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		t.Fatal(err)
	}
	return uint16(port)
}

func TestCheckPortHTTPAcceptsApplicationResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		http.Error(writer, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	if err := checkPort(testPort(t, server.Listener.Addr().String()), "http"); err != nil {
		t.Fatalf("HTTP service should be ready even with a 404 response: %v", err)
	}
}

func TestCheckPortTCP(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	go func() {
		connection, acceptErr := listener.Accept()
		if acceptErr == nil {
			_ = connection.Close()
		}
	}()

	if err := checkPort(testPort(t, listener.Addr().String()), "tcp"); err != nil {
		t.Fatalf("TCP service should be ready: %v", err)
	}
}
