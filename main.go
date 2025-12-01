package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/process"
)

// Struktur untuk respon penggunaan CPU total
type CPUUsage struct {
	Percentage float64 `json:"usage_percent"`
	Timestamp  int64   `json:"timestamp"`
}

// Struktur untuk detail setiap proses
type ProcessDetail struct {
	PID     int32   `json:"pid"`
	Name    string  `json:"name"`
	CPUUtil float64 `json:"cpu_percent"`
	Memory  uint64  `json:"memory_usage_bytes"`
}

// ===============================================
// HANDLER UNTUK PENGGUNAAN CPU TOTAL (/api/cpu/usage)
// ===============================================
func cpuUsageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Mengukur rata-rata penggunaan CPU selama 500 milidetik (0.5 detik)
	// true: untuk mendapatkan penggunaan per core (optional)
	// false: untuk mendapatkan total rata-rata CPU (yang kita gunakan)
	percentages, err := cpu.Percent(500*time.Millisecond, false)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get CPU usage: %v", err), http.StatusInternalServerError)
		return
	}

	// Buat struct respon
	status := CPUUsage{
		Percentage: percentages[0], // Ambil persentase total
		Timestamp:  time.Now().Unix(),
	}

	// Konversi struct ke JSON
	w.Header().Set("Content-Type", "application/json")
	if json.NewEncoder(w).Encode(status) != nil {
		http.Error(w, "Error generating response", http.StatusInternalServerError)
	}
}

// ===============================================
// HANDLER UNTUK DAFTAR PROSES (/api/processes)
// ===============================================
func processesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ambil semua proses yang sedang berjalan
	procs, err := process.Processes()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list processes: %v", err), http.StatusInternalServerError)
		return
	}

	details := []ProcessDetail{}
	
	// Iterasi dan ambil detail penting
	for _, p := range procs {
		// Dapatkan detail, abaikan error jika proses sudah mati (nil)
		name, _ := p.Name()
		
		// CPUPercent perlu dipanggil dua kali (atau secara berkala) agar nilainya akurat
		// Di sini kita gunakan nilai yang tersedia saat ini (mungkin 0.0 jika baru dimulai)
		cpuUtil, _ := p.CPUPercent() 
		memInfo, _ := p.MemoryInfo()

		// Hanya tambahkan jika memori info tersedia
		if memInfo != nil {
			details = append(details, ProcessDetail{
				PID:     p.Pid,
				Name:    name,
				CPUUtil: cpuUtil,
				Memory:  memInfo.RSS, // Resident Set Size (memori fisik yang digunakan)
			})
		}
	}

	// Konversi slice struct ke JSON
	w.Header().Set("Content-Type", "application/json")
	
	// Sortasi atau limitasi (opsional) sebelum encode
	// ...

	if json.NewEncoder(w).Encode(details) != nil {
		http.Error(w, "Error generating response", http.StatusInternalServerError)
	}
}

// ===============================================
// FUNGSI UTAMA (MAIN)
// ===============================================
func main() {
	// Daftarkan handler
	http.HandleFunc("/api/cpu/usage", cpuUsageHandler)
	http.HandleFunc("/api/processes", processesHandler)

	port := ":8080"
	fmt.Printf("CPU Monitoring API running on http://localhost%s\n", port)
	
	// Jalankan server
	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Println("Server failed:", err)
	}
}