package utils

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime"
	"runtime/pprof"
	"time"
)

// Profiler handles CPU and memory profiling.
type Profiler struct {
	cpuFile *os.File
	memFile *os.File
	enabled bool
}

// NewProfiler creates a new profiler.
func NewProfiler(enabled bool, outputDir string) *Profiler {
	if !enabled {
		return &Profiler{enabled: false}
	}

	if outputDir == "" {
		outputDir = "./output"
	}
	os.MkdirAll(outputDir, 0755)

	return &Profiler{enabled: true}
}

// Start begins CPU profiling.
func (p *Profiler) Start(outputDir string) error {
	if !p.enabled {
		return nil
	}

	cpuPath := fmt.Sprintf("%s/cpu.pprof", outputDir)
	f, err := os.Create(cpuPath)
	if err != nil {
		return err
	}
	p.cpuFile = f

	if err := pprof.StartCPUProfile(f); err != nil {
		return err
	}

	// Start memory stats logging
	go p.logMemStats()

	// Start pprof HTTP server
	go func() {
		log.Println("pprof server listening on :6060")
		http.ListenAndServe("localhost:6060", nil)
	}()

	return nil
}

// Stop ends profiling and writes memory profile.
func (p *Profiler) Stop(outputDir string) {
	if !p.enabled {
		return
	}

	pprof.StopCPUProfile()
	if p.cpuFile != nil {
		p.cpuFile.Close()
	}

	memPath := fmt.Sprintf("%s/heap.pprof", outputDir)
	f, err := os.Create(memPath)
	if err != nil {
		return
	}
	defer f.Close()

	pprof.WriteHeapProfile(f)
}

func (p *Profiler) logMemStats() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		log.Printf("[MEM] Alloc=%dMB Sys=%dMB Goroutines=%d",
			m.Alloc/1024/1024, m.Sys/1024/1024, runtime.NumGoroutine())
	}
}
