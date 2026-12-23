// OpenAVR Remote pour Windows : petit serveur local qui relaie l'interface web
// vers l'ampli (protocole texte Pioneer, TCP 8102/23) et l'ouvre dans une fenêtre Edge.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"openavr/web"

	_ "embed"
)

var indexHTML = web.IndexHTML

//go:embed bridge.js
var bridgeJS string

const listenAddr = "127.0.0.1:18923"

type hub struct {
	mu      sync.Mutex
	subs    map[chan []byte]bool
	status  string
	conn    net.Conn
	gen     int
	lastSub time.Time
	hadSub  bool
}

var h = &hub{subs: map[chan []byte]bool{}, status: "disconnected", lastSub: time.Now()}

func (h *hub) emit(t, d string) {
	b, _ := json.Marshal(map[string]string{"t": t, "d": d})
	h.mu.Lock()
	if t == "status" {
		h.status = d
	}
	for c := range h.subs {
		select {
		case c <- b:
		default:
		}
	}
	h.mu.Unlock()
}

func (h *hub) connect(addr string) {
	h.mu.Lock()
	h.gen++
	gen := h.gen
	if h.conn != nil {
		h.conn.Close()
		h.conn = nil
	}
	h.mu.Unlock()
	h.emit("status", "connecting")
	go func() {
		c, err := net.DialTimeout("tcp", addr, 4*time.Second)
		if err != nil {
			h.mu.Lock()
			same := gen == h.gen
			h.mu.Unlock()
			if same {
				h.emit("error", err.Error())
				h.emit("status", "disconnected")
			}
			return
		}
		if tc, ok := c.(*net.TCPConn); ok {
			tc.SetKeepAlive(true)
			tc.SetNoDelay(true)
		}
		h.mu.Lock()
		if gen != h.gen {
			h.mu.Unlock()
			c.Close()
			return
		}
		h.conn = c
		h.mu.Unlock()
		h.emit("status", "connected")
		r := bufio.NewReader(c)
		var line strings.Builder
		for {
			b, err := r.ReadByte()
			if err != nil {
				break
			}
			if b == '\r' || b == '\n' {
				if line.Len() > 0 {
					h.emit("line", line.String())
					line.Reset()
				}
			} else {
				line.WriteByte(b)
			}
		}
		c.Close()
		h.mu.Lock()
		same := gen == h.gen
		if same {
			h.conn = nil
		}
		h.mu.Unlock()
		if same {
			h.emit("status", "disconnected")
		}
	}()
}

func (h *hub) send(cmd string) {
	h.mu.Lock()
	c := h.conn
	h.mu.Unlock()
	if c == nil {
		return
	}
	c.SetWriteDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write([]byte(cmd + "\r")); err != nil {
		h.emit("error", err.Error())
		c.Close()
	}
}

// Recherche automatique : teste toutes les adresses du réseau local (/24).
var discovering sync.Mutex

func localPrefixes() []string {
	if v := os.Getenv("OPENAVR_PREFIXES"); v != "" { // pour les tests
		return strings.Split(v, ",")
	}
	seen := map[string]bool{}
	var out []string
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := n.IP.To4()
			if ip == nil || !ip.IsPrivate() {
				continue
			}
			p := fmt.Sprintf("%d.%d.%d.", ip[0], ip[1], ip[2])
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// probe renvoie le modèle ("" si inconnu) et true si l'adresse répond comme un ampli Pioneer.
func probe(ip string, port int) (string, bool) {
	c, err := net.DialTimeout("tcp", net.JoinHostPort(ip, strconv.Itoa(port)), 450*time.Millisecond)
	if err != nil {
		return "", false
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(1600 * time.Millisecond))
	c.Write([]byte("\r?RGD\r?P\r"))
	r := bufio.NewReader(c)
	pioneer := false
	for {
		l, err := r.ReadString('\n')
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "RGD") {
			m := l[3:]
			if lt, gt := strings.LastIndex(l, "<"), strings.LastIndex(l, ">"); lt >= 0 && gt > lt {
				m = l[lt+1 : gt]
			}
			return strings.TrimSpace(strings.SplitN(m, "/", 2)[0]), true
		}
		if strings.HasPrefix(l, "PWR0") || strings.HasPrefix(l, "PWR1") {
			pioneer = true
		}
		if err != nil {
			return "", pioneer
		}
	}
}

func discover(arg string) {
	port, err := strconv.Atoi(arg)
	if err != nil || (port != 8102 && port != 23) {
		port = 8102
	}
	if !discovering.TryLock() {
		return
	}
	go func() {
		defer discovering.Unlock()
		prefixes := localPrefixes()
		if len(prefixes) == 0 {
			h.emit("discover", "nonetwork")
			return
		}
		sem := make(chan struct{}, 64)
		var wg sync.WaitGroup
		for _, p := range prefixes {
			for i := 1; i < 255; i++ {
				ip := p + strconv.Itoa(i)
				wg.Add(1)
				sem <- struct{}{}
				go func() {
					defer func() { <-sem; wg.Done() }()
					if model, ok := probe(ip, port); ok {
						h.emit("found", ip+"|"+model)
					}
				}()
			}
		}
		wg.Wait()
		h.emit("discover", "done")
	}()
}

func api(fn func(string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Refuse les requêtes venant d'autres sites (en-tête impossible à ajouter sans autorisation CORS)
		if r.Method != http.MethodPost || r.Header.Get("X-Amp") != "1" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
		fn(strings.TrimSpace(string(b)))
		w.WriteHeader(http.StatusNoContent)
	}
}

// localOnly refuse les noms de site qui pointent vers 127.0.0.1 (DNS rebinding) : pour le navigateur,
// un tel site serait « le même » que l'application et pourrait envoyer l'en-tête X-Amp.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != listenAddr {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	ch := make(chan []byte, 512)
	h.mu.Lock()
	h.subs[ch] = true
	h.hadSub = true
	st := h.status
	h.mu.Unlock()
	b, _ := json.Marshal(map[string]string{"t": "status", "d": st})
	fmt.Fprintf(w, "data: %s\n\n", b)
	fl.Flush()
	tick := time.NewTicker(15 * time.Second)
	defer func() {
		tick.Stop()
		h.mu.Lock()
		delete(h.subs, ch)
		h.lastSub = time.Now()
		h.mu.Unlock()
	}()
	for {
		select {
		case m := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", m)
			fl.Flush()
		case <-tick.C:
			fmt.Fprint(w, ": ping\n\n")
			fl.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func page() string {
	return strings.Replace(indexHTML, "<script>\n\"use strict\";", "<script src=\"/bridge.js\"></script>\n<script>\n\"use strict\";", 1)
}

func openWindow(url string) {
	cands := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(os.Getenv("ProgramFiles"), `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(os.Getenv("LocalAppData"), `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(os.Getenv("ProgramFiles"), `Google\Chrome\Application\chrome.exe`),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), `Google\Chrome\Application\chrome.exe`),
	}
	profile := filepath.Join(os.Getenv("LocalAppData"), "OpenAVR-Remote", "fenetre")
	os.MkdirAll(profile, 0o755)
	for _, p := range cands {
		if _, err := os.Stat(p); err == nil {
			cmd := exec.Command(p, "--app="+url, "--user-data-dir="+profile, "--window-size=460,960",
				"--no-first-run", "--no-default-browser-check", "--disable-features=Translate")
			if cmd.Start() == nil {
				return
			}
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func main() {
	url := "http://" + listenAddr + "/"
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		// Déjà lancé : on rouvre simplement la fenêtre
		openWindow(url)
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, page())
	})
	mux.HandleFunc("/bridge.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		io.WriteString(w, bridgeJS)
	})
	mux.HandleFunc("/api/events", events)
	mux.HandleFunc("/api/connect", api(h.connect))
	mux.HandleFunc("/api/disconnect", api(func(string) {
		h.mu.Lock()
		h.gen++
		if h.conn != nil {
			h.conn.Close()
			h.conn = nil
		}
		h.mu.Unlock()
		h.emit("status", "disconnected")
	}))
	mux.HandleFunc("/api/send", api(h.send))
	mux.HandleFunc("/api/discover", api(discover))
	go http.Serve(ln, localOnly(mux))
	openWindow(url)

	// Quitte quand la fenêtre est fermée depuis un moment
	for {
		time.Sleep(5 * time.Second)
		h.mu.Lock()
		idle := len(h.subs) == 0 && time.Since(h.lastSub) > 20*time.Second
		never := !h.hadSub && time.Since(h.lastSub) > 120*time.Second
		h.mu.Unlock()
		if idle || never {
			os.Exit(0)
		}
	}
}
