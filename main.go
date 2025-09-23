package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"

	"github.com/gorilla/websocket"
)

func main() {
	// Parse command line flags
	port := flag.String("port", "3000", "Local port to expose (default: 3000)")
	server := flag.String("server", "your-server.com:8080", "Server address")
	clientID := flag.String("client", "client1", "Client ID for the tunnel")
	flag.Parse()

	// Build server URL
	serverURL := url.URL{Scheme: "ws", Host: *server, Path: "/ws/" + *clientID}

	fmt.Printf("🚀 Starting simple tunnel...\n")
	fmt.Printf("🔗 Local:  http://localhost:%s\n", *port)
	fmt.Printf("🌐 Server: %s\n", serverURL.String())
	fmt.Println()

	// Connect to server
	conn, _, err := websocket.DefaultDialer.Dial(serverURL.String(), nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer conn.Close()

	log.Println("✅ Connected to server! Ready to forward requests.")

	// Handle incoming requests
	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			log.Println("Error reading:", err)
			break
		}

		method := msg["method"].(string)
		path := msg["path"].(string)
		body := []byte(msg["body"].(string))

		// Forward request to localhost
		localURL := fmt.Sprintf("http://localhost:%s/%s", *port, path)
		req, _ := http.NewRequest(method, localURL, bytes.NewReader(body))

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("❌ Error forwarding to localhost:%s - %v\n", *port, err)
			conn.WriteMessage(websocket.TextMessage, []byte("Error: "+err.Error()))
			continue
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)
		log.Printf("✅ %s /%s -> %d\n", method, path, resp.StatusCode)
		conn.WriteMessage(websocket.TextMessage, respBody)
	}
}
