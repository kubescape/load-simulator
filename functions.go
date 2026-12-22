package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

var httpServerAddr = "localhost:8080"

func httpServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("Hello, World!"))
	})
	err := http.ListenAndServe(httpServerAddr, mux)
	if err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}
}

// dnsNameCount is the size of the fixed set of names that dnsFunc looks up.
const dnsNameCount = 100

var dnsLookups atomic.Uint64

// dnsHostname returns the name for the n-th lookup. The names repeat, so a
// consumer that checks the reputation of each new domain pays for a small fixed
// set and not for every lookup. nip.io maps the hex label to an IPv4 address, and
// c00002xx is 192.0.2.0/24, which is reserved for documentation (RFC 5737).
func dnsHostname(n uint64) string {
	return fmt.Sprintf("c00002%02x.nip.io", n%dnsNameCount)
}

func dnsFunc() {
	hostname := dnsHostname(dnsLookups.Add(1) - 1)

	// Create a custom resolver with no caching
	resolver := &net.Resolver{
		PreferGo: true, // Use Go's DNS resolver instead of system resolver
	}

	// Go's resolver keeps no cache, so each call sends a DNS query
	_, err := resolver.LookupHost(context.Background(), hostname)
	if err != nil {
		log.Println("Error performing DNS lookup for", hostname, ":", err)
	}
}

func execFunc() {
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		log.Println("Error executing command:", err)
	}
}

func hardlinkFunc() {
	if _, err := os.Stat("/tmp/source_file"); os.IsNotExist(err) {
		_ = os.WriteFile("/tmp/source_file", []byte("test"), 0644)
	}
	newUUID, err := uuid.NewUUID()
	if err != nil {
		return
	}
	dest := "/tmp/hardlink_" + newUUID.String()
	err = os.Link("/tmp/source_file", dest)
	if err != nil {
		log.Println("Error creating hard link:", err)
	}
	_ = os.Remove(dest)
}

func httpFunc() {
	resp, err := http.Get("http://" + httpServerAddr)
	if err != nil {
		log.Println("Error making HTTP request:", err)
		return
	}
	_ = resp.Body.Close()
}

func networkFunc() {
	conn, err := net.DialTimeout("tcp", httpServerAddr, time.Second)
	if err != nil {
		log.Println("Error connecting to", httpServerAddr, err)
		return
	}
	_ = conn.Close()
}

func openFunc() {
	file, err := os.Open("/dev/null")
	if err != nil {
		log.Println("Error opening file:", err)
		return
	}
	_ = file.Close()
}

func symlinkFunc() {
	newUUID, err := uuid.NewUUID()
	if err != nil {
		return
	}
	dest := "/tmp/synlink_" + newUUID.String()
	err = os.Symlink("/dev/null", dest)
	if err != nil {
		log.Println("Error creating hard link:", err)
	}
	_ = os.Remove(dest)
}

func loadSingleCPU(ctx context.Context, loadPercent int) {
	// Ensure loadPercent is within valid range (0-1000 for 0-100%)
	if loadPercent < 0 {
		loadPercent = 0
	} else if loadPercent > 1000 {
		loadPercent = 1000
	}

	// Calculate sleep time to achieve desired CPU load
	// For 25% load, we need to sleep 75% of the time
	sleepTime := time.Duration(1000-loadPercent) * time.Microsecond
	workTime := time.Duration(loadPercent) * time.Microsecond

	log.Printf("Starting CPU load generator at %d%% (sleep: %v, work: %v)",
		loadPercent/10, sleepTime, workTime)

	for {
		select {
		case <-ctx.Done():
			log.Println("CPU load generator stopped")
			return
		default:
			// Do some CPU-intensive work for the specified duration
			start := time.Now()
			for time.Since(start) < workTime {
				// CPU-intensive SHA256 hash calculation
				data := []byte("load-simulator-cpu-work")
				hash := sha256.Sum256(data)
				_ = hash
			}

			// Sleep for the remaining time to achieve desired load percentage
			time.Sleep(sleepTime)
		}
	}
}
