package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type CPUInfo struct {
	UsagePercent float64 `json:"usage_percent"`
	Cores        int     `json:"cores"`
}

type MemoryInfo struct {
	TotalGB float64 `json:"total_gb"`
	UsedGB  float64 `json:"used_gb"`
	Percent float64 `json:"percent"`
}

type DiskInfo struct {
	Mount   string  `json:"mount"`
	TotalGB float64 `json:"total_gb"`
	UsedGB  float64 `json:"used_gb"`
	Percent float64 `json:"percent"`
}

type NetworkInfo struct {
	RXBytes uint64 `json:"rx_bytes"`
	TXBytes uint64 `json:"tx_bytes"`
}

type ProcessInfo struct {
	Name     string  `json:"name"`
	PID      uint32  `json:"pid"`
	CPU      float64 `json:"cpu"`
	MemoryMB float64 `json:"memory_mb"`
}

type MetricsSnapshot struct {
	Hostname  string        `json:"hostname"`
	Timestamp string        `json:"timestamp"`
	CPU       CPUInfo       `json:"cpu"`
	Memory    MemoryInfo    `json:"memory"`
	Disks     []DiskInfo    `json:"disks"`
	Network   NetworkInfo   `json:"network"`
	Processes []ProcessInfo `json:"processes"`
}

func runPS(script string) string {
	cmd := exec.Command("powershell", "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = nil
	cmd.Run()
	return strings.TrimSpace(out.String())
}

func collect() MetricsSnapshot {
	hostname, _ := os.Hostname()

	cpuScript := `try { $l = (Get-CimInstance Win32_Processor -ErrorAction Stop | Measure-Object -Property LoadPercentage -Average).Average; if (-not $l) { $l = 0 }; [math]::Round($l, 1) } catch { 0 }`
	cpuStr := runPS(cpuScript)
	cpuVal := 0.0
	fmt.Sscanf(cpuStr, "%f", &cpuVal)

	coresScript := `(Get-CimInstance Win32_Processor).NumberOfLogicalProcessors`
	coresStr := runPS(coresScript)
	cores := 1
	fmt.Sscanf(coresStr, "%d", &cores)

	memScript := `$os = Get-CimInstance Win32_OperatingSystem; $t = [math]::Round($os.TotalVisibleMemorySize/1mb,2); $f = [math]::Round($os.FreePhysicalMemory/1mb,2); $u = [math]::Round($t-$f,2); $p = [math]::Round(($u/$t)*100,1); "$t|$u|$p"`
	memStr := runPS(memScript)
	parts := strings.Split(memStr, "|")
	var totalGB, usedGB, memPct float64
	if len(parts) == 3 {
		fmt.Sscanf(parts[0], "%f", &totalGB)
		fmt.Sscanf(parts[1], "%f", &usedGB)
		fmt.Sscanf(parts[2], "%f", &memPct)
	}

	diskScript := `Get-CimInstance Win32_LogicalDisk -Filter "DriveType=3" | ForEach-Object { $t=[math]::Round($_.Size/1gb,2); $u=[math]::Round(($_.Size-$_.FreeSpace)/1gb,2); $p=[math]::Round(($u/$t)*100,1); "$($_.DeviceID)|$t|$u|$p" }`
	diskOut := runPS(diskScript)
	var disks []DiskInfo
	for _, line := range strings.Split(diskOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		dp := strings.Split(line, "|")
		if len(dp) == 4 {
			var tg, ug, pct float64
			fmt.Sscanf(dp[1], "%f", &tg)
			fmt.Sscanf(dp[2], "%f", &ug)
			fmt.Sscanf(dp[3], "%f", &pct)
			disks = append(disks, DiskInfo{Mount: dp[0], TotalGB: tg, UsedGB: ug, Percent: pct})
		}
	}

	netScript := `$adapters = Get-CimInstance Win32_NetworkAdapter -ErrorAction SilentlyContinue | Where-Object { $_.NetEnabled -eq $true -and $_.Speed -gt 0 }; $rx = 0; $tx = 0; $adapters | ForEach-Object { $stats = Get-CimInstance Win32_NetworkAdapterStatistics -ErrorAction SilentlyContinue -Filter "Name='$($_.Name.Replace("'","''"))'"; if ($stats) { $rx += $stats.BytesReceivedPersec; $tx += $stats.BytesSentPersec } }; "$rx|$tx"`
	netOut := runPS(netScript)
	var rxBytes, txBytes uint64
	netParts := strings.Split(netOut, "|")
	if len(netParts) == 2 {
		fmt.Sscanf(netParts[0], "%d", &rxBytes)
		fmt.Sscanf(netParts[1], "%d", &txBytes)
	}

	procScript := `Get-Process | Sort-Object CPU -Descending | Select-Object -First 20 Name, Id, CPU, WorkingSet | ForEach-Object { $n=$_.Name -replace '[\|;]',''; "$n;$($_.Id);$(if($_.CPU){[math]::Round($_.CPU,1)}else{0});$([math]::Round($_.WorkingSet/1mb,2))" }`
	procOut := runPS(procScript)
	var processes []ProcessInfo
	for _, line := range strings.Split(procOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		pp := strings.Split(line, ";")
		if len(pp) == 4 {
			var pid uint32
			var cpu float64
			var memMb float64
			fmt.Sscanf(pp[1], "%d", &pid)
			fmt.Sscanf(pp[2], "%f", &cpu)
			fmt.Sscanf(pp[3], "%f", &memMb)
			processes = append(processes, ProcessInfo{Name: pp[0], PID: pid, CPU: cpu, MemoryMB: memMb})
		}
	}

	return MetricsSnapshot{
		Hostname:  hostname,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		CPU:       CPUInfo{UsagePercent: cpuVal, Cores: cores},
		Memory:    MemoryInfo{TotalGB: totalGB, UsedGB: usedGB, Percent: memPct},
		Disks:     disks,
		Network:   NetworkInfo{RXBytes: rxBytes, TXBytes: txBytes},
		Processes: processes,
	}
}

func main() {
	apiURL := flag.String("api-url", "http://localhost:8080", "API server URL")
	interval := flag.Int("interval", 5, "Collection interval in seconds")
	flag.Parse()

	hostname, _ := os.Hostname()
	log.Printf("sysguard-agent starting: hostname=%s api=%s interval=%ds", hostname, *apiURL, *interval)

	client := &http.Client{Timeout: 10 * time.Second}

	for {
		metrics := collect()
		data, err := json.Marshal(metrics)
		if err != nil {
			log.Printf("marshal error: %v", err)
			time.Sleep(time.Duration(*interval) * time.Second)
			continue
		}

		resp, err := client.Post(*apiURL+"/api/metrics", "application/json", bytes.NewReader(data))
		if err != nil {
			log.Printf("send error: %v", err)
		} else {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				fmt.Print(".")
			} else {
				log.Printf("bad status: %d", resp.StatusCode)
			}
		}
		time.Sleep(time.Duration(*interval) * time.Second)
	}
}
