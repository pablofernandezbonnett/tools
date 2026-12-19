package gateway

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dev-edge/internal/config"
)

func TestGatewayProxiesWebSocket(t *testing.T) {
	const exampleKey = "dGhlIHNhbXBsZSBub25jZQ=="
	const exampleAccept = "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="
	// Send a masked "hi" text frame from the client and an unmasked "ok" from the server.
	clientFrame := []byte{0x81, 0x82, 1, 2, 3, 4, 'h' ^ 1, 'i' ^ 2}
	serverFrame := []byte{0x81, 2, 'o', 'k'}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() != "/room?name=dev" || r.Header.Get("Upgrade") != "websocket" ||
			r.Header.Get("Sec-WebSocket-Key") != exampleKey {
			http.Error(w, "unexpected upstream handshake", http.StatusBadRequest)
			return
		}
		conn, stream, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Error(err)
			return
		}
		if _, err := fmt.Fprintf(stream, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Accept: %s\r\n\r\n", exampleAccept); err != nil {
			t.Error(err)
			return
		}
		if err := stream.Flush(); err != nil {
			t.Error(err)
			return
		}
		frame := make([]byte, len(clientFrame))
		if _, err := io.ReadFull(stream, frame); err != nil {
			t.Error(err)
			return
		}
		if !bytes.Equal(frame, clientFrame) {
			t.Errorf("client frame = %x, want %x", frame, clientFrame)
			return
		}
		if _, err := conn.Write(serverFrame); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(upstream.Close)

	app, err := New(config.Config{
		Listen: "127.0.0.1:8080",
		Routes: []config.Route{{PathPrefix: "/ws", Target: upstream.URL, StripPrefix: true}},
	}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewServer(app.server.Handler)
	t.Cleanup(proxy.Close)

	addr := proxy.Listener.Addr().String()
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintf(conn, "GET /ws/room?name=dev HTTP/1.1\r\nHost: %s\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\n\r\n", addr, exampleKey); err != nil {
		t.Fatal(err)
	}
	stream := bufio.NewReader(conn)
	response, err := http.ReadResponse(stream, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusSwitchingProtocols || response.Header.Get("Sec-WebSocket-Accept") != exampleAccept {
		t.Fatalf("unexpected handshake response: %s %v", response.Status, response.Header)
	}
	if _, err := conn.Write(clientFrame); err != nil {
		t.Fatal(err)
	}
	frame := make([]byte, len(serverFrame))
	if _, err := io.ReadFull(stream, frame); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(frame, serverFrame) {
		t.Fatalf("server frame = %x, want %x", frame, serverFrame)
	}
}
