package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
)

var targetPort int
var listenPort int
var isWSS bool

func main() {
	flag.IntVar(&targetPort, "targetPort", 9222, "Target port")
	flag.IntVar(&listenPort, "listenPort", 9223, "Listen Port")
	flag.BoolVar(&isWSS, "wss", false, "Replace ws with wss")
	flag.Parse()

	chromeDevToolsClient := NewChromeDevToolsClient(targetPort, isWSS)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", listenPort),
		Handler: chromeDevToolsClient,
	}
	log.Fatal(server.ListenAndServe())
}

type ChromeDevToolsClient struct {
	targetHostPort string // chrome cdp port
	isWSS          bool
	client         *http.Client
	proxy          *httputil.ReverseProxy
}

func NewChromeDevToolsClient(port int, isWSS bool) *ChromeDevToolsClient {
	hostPort := net.JoinHostPort("localhost", strconv.Itoa(port))
	return &ChromeDevToolsClient{
		targetHostPort: hostPort,
		isWSS:          isWSS,
		client:         &http.Client{},
		proxy:          httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: hostPort}),
	}
}

func (c *ChromeDevToolsClient) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Println("ServeHTTP", r.URL.Scheme, r.Host, r.Method, r.URL.Host, r.URL.Path)

	// https://chromedevtools.github.io/devtools-protocol/
	if r.Method == http.MethodGet && r.URL.Path == "/json/version" || r.URL.Path == "/json/version/" {
		c.handleJsonVersion(w, r)
		return
	} else if r.Method == http.MethodGet && (r.URL.Path == "/json" || r.URL.Path == "/json/list" || r.URL.Path == "/json/list/") {
		c.handleJsonList(w, r)
		return
	}
	c.proxy.ServeHTTP(w, r)
}

/*
{
   "Browser": "Chrome/138.0.7204.168",
   "Protocol-Version": "1.3",
   "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36",
   "V8-Version": "13.8.258.29",
   "WebKit-Version": "537.36 (@3e8d82e86e9f508e88ed406c2a24657a6c691d30)",
   "webSocketDebuggerUrl": "ws://127.0.0.1:9222/devtools/browser/cd1460bb-b92a-48c4-b9a4-2f9d2bb56eb9"
}
*/

func (c *ChromeDevToolsClient) handleJsonVersion(w http.ResponseWriter, r *http.Request) {
	wsScheme := "ws"
	if c.isWSS {
		wsScheme = "wss"
	}
	publicHostPort := r.Host
	log.Println("handleJsonVersion", "publicHostPort", publicHostPort, "targetHostPort", c.targetHostPort)
	resp, err := c.client.Get(fmt.Sprintf("http://%s%s", c.targetHostPort, r.URL.Path))
	if err != nil {
		log.Printf("Failed to get JSON version: %v", err)
		http.Error(w, "Failed to get JSON version", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response body: %v", err)
		http.Error(w, "Failed to read response body", http.StatusInternalServerError)
		return
	}
	var kv map[string]string = make(map[string]string)
	err = json.Unmarshal(body, &kv)
	if err != nil {
		log.Printf("Failed to unmarshal response body: %v", err)
		http.Error(w, "Failed to unmarshal response body", http.StatusInternalServerError)
		return
	}
	if value, ok := kv["webSocketDebuggerUrl"]; ok {
		newValue := strings.Replace(value, fmt.Sprintf("%s://%s", "ws", c.targetHostPort), fmt.Sprintf("%s://%s", wsScheme, publicHostPort), 1)
		kv["webSocketDebuggerUrl"] = newValue
		log.Println("handleJsonVersion", "webSocketDebuggerUrl", value, "->", newValue)
	}
	newBody, err := json.Marshal(kv)
	if err != nil {
		log.Printf("Failed to marshal response body: %v", err)
		http.Error(w, "Failed to marshal response body", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(newBody)))
	w.Write(newBody)
}

/*
	[ {
	   "description": "",
	   "devtoolsFrontendUrl": "https://chrome-devtools-frontend.appspot.com/serve_rev/@3e8d82e86e9f508e88ed406c2a24657a6c691d30/inspector.html?ws=127.0.0.1:9222/devtools/page/27E11288C91F165BAD7EE067BE0AE806",
	   "id": "27E11288C91F165BAD7EE067BE0AE806",
	   "title": "127.0.0.1:9223/json/list",
	   "type": "page",
	   "url": "http://127.0.0.1:9223/json/list",
	   "webSocketDebuggerUrl": "ws://127.0.0.1:9222/devtools/page/27E11288C91F165BAD7EE067BE0AE806"
	}, {

	   "description": "",
	   "devtoolsFrontendUrl": "https://chrome-devtools-frontend.appspot.com/serve_rev/@3e8d82e86e9f508e88ed406c2a24657a6c691d30/inspector.html?ws=127.0.0.1:9222/devtools/page/1E1D21B1414274C6CF030C42EDEE860F",
	   "id": "1E1D21B1414274C6CF030C42EDEE860F",
	   "title": "127.0.0.1:9223/json/version",
	   "type": "page",
	   "url": "http://127.0.0.1:9223/json/version",
	   "webSocketDebuggerUrl": "ws://127.0.0.1:9222/devtools/page/1E1D21B1414274C6CF030C42EDEE860F"
	} ]
*/
func (c *ChromeDevToolsClient) handleJsonList(w http.ResponseWriter, r *http.Request) {
	wsScheme := "ws"
	if c.isWSS {
		wsScheme = "wss"
	}
	publicHostPort := r.Host
	log.Println("handleJsonList", "publicHostPort", publicHostPort, "targetHostPort", c.targetHostPort)
	resp, err := c.client.Get(fmt.Sprintf("http://%s%s", c.targetHostPort, r.URL.Path))
	if err != nil {
		log.Printf("Failed to get JSON list: %v", err)
		http.Error(w, "Failed to get JSON list", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response body: %v", err)
		http.Error(w, "Failed to read response body", http.StatusInternalServerError)
		return
	}
	var kvl []map[string]string = make([]map[string]string, 0)
	err = json.Unmarshal(body, &kvl)
	if err != nil {
		log.Printf("Failed to unmarshal response body: %v", err)
		http.Error(w, "Failed to unmarshal response body", http.StatusInternalServerError)
		return
	}
	for _, kv := range kvl {
		if value, ok := kv["devtoolsFrontendUrl"]; ok {
			newValue := strings.Replace(value, fmt.Sprintf("%s=%s", "ws", c.targetHostPort), fmt.Sprintf("%s=%s", wsScheme, publicHostPort), 1)
			kv["devtoolsFrontendUrl"] = newValue
			log.Println("handleJsonList", "devtoolsFrontendUrl", value, "->", newValue)
		}
		if value, ok := kv["webSocketDebuggerUrl"]; ok {
			newValue := strings.Replace(value, fmt.Sprintf("%s://%s", "ws", c.targetHostPort), fmt.Sprintf("%s://%s", wsScheme, publicHostPort), 1)
			kv["webSocketDebuggerUrl"] = newValue
			log.Println("handleJsonList", "webSocketDebuggerUrl", value, "->", newValue)
		}
	}

	newBody, err := json.Marshal(kvl)
	if err != nil {
		log.Printf("Failed to marshal response body: %v", err)
		http.Error(w, "Failed to marshal response body", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(newBody)))
	w.Write(newBody)
}
