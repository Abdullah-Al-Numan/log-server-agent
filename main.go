package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

// Response structure sent to Docker/NestJS
type FingerprintResponse struct {
	Fingerprint string            `json:"fingerprint"`
	Raw         map[string]string `json:"raw"`
	Algo        string            `json:"algo"`
}

// Read Linux machine-id (very stable)
func getMachineID() string {
	paths := []string{"/etc/machine-id", "/var/lib/dbus/machine-id"}
	for _, p := range paths {
		data, err := ioutil.ReadFile(p)
		if err == nil && len(data) > 0 {
			id := strings.TrimSpace(string(data))
			if id != "" {
				return id
			}
		}
	}
	return "unknown"
}

// Get first non-loopback MAC address
func getMac() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "unknown"
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if len(iface.HardwareAddr) > 0 {
			return iface.HardwareAddr.String()
		}
	}

	return "unknown"
}

// Get CPU model (works on both Linux and Mac)
func getCpuModel() string {
	// Try Linux first
	out, err := exec.Command("bash", "-c",
		`awk -F: '/model name/ {print $2; exit}' /proc/cpuinfo | sed 's/^ //'`,
	).Output()
	if err == nil {
		cpu := strings.TrimSpace(string(out))
		if cpu != "" {
			return cpu
		}
	}
	
	// Try macOS
	out, err = exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output()
	if err == nil {
		cpu := strings.TrimSpace(string(out))
		if cpu != "" {
			return cpu
		}
	}
	
	return "unknown"
}

func getHostname() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "unknown"
	}
	return h
}

// Build the fingerprint from all hardware info
func buildFingerprint() FingerprintResponse {
	raw := map[string]string{
		"machineId": getMachineID(),
		"mac":       getMac(),
		"cpu":       getCpuModel(),
		"hostname":  getHostname(),
	}

	rawBytes, _ := json.Marshal(raw)
	sum := sha256.Sum256(rawBytes)

	return FingerprintResponse{
		Fingerprint: hex.EncodeToString(sum[:]),
		Raw:         raw,
		Algo:        "sha256",
	}
}

func main() {
	// Port and key are configurable via env
	port := os.Getenv("AGENT_PORT")
	if port == "" {
		port = "3001"
	}
	agentKey := os.Getenv("AGENT_KEY") // shared secret with your Docker app

	mux := http.NewServeMux()

	// Simple health endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	// Main fingerprint endpoint
	mux.HandleFunc("/fingerprint", func(w http.ResponseWriter, r *http.Request) {
		// Simple auth: require header if AGENT_KEY is set
		if agentKey != "" {
			if r.Header.Get("X-Agent-Key") != agentKey {
				w.WriteHeader(http.StatusForbidden)
				fmt.Fprint(w, `{"message":"forbidden"}`)
				return
			}
		}

		resp := buildFingerprint()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	addr := "127.0.0.1:" + port
	log.Printf("license-agent listening on %s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
