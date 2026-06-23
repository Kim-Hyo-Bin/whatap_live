package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type CPULog struct {
	User      uint64
	Nice      uint64
	System    uint64
	Idle      uint64
	Iowait    uint64
	Irq       uint64
	Softirq   uint64
	Steal     uint64
	Guest     uint64
	GuestNice uint64
}

func getCPUTicks(procRoot string) (CPULog, error) {
	var log CPULog
	file, err := os.ReadFile(procRoot + "/stat")
	if err != nil {
		return log, err
	}

	lines := strings.Split(string(file), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "cpu" {
			nums := make([]uint64, len(fields)-1)
			for i := 1; i < len(fields); i++ {
				nums[i-1], _ = strconv.ParseUint(fields[i], 10, 64)
			}
			log.User = nums[0]
			log.Nice = nums[1]
			log.System = nums[2]
			log.Idle = nums[3]
			log.Iowait = nums[4]
			log.Irq = nums[5]
			log.Softirq = nums[6]
			if len(nums) > 7 {
				log.Steal = nums[7]
			}
			return log, nil
		}
	}
	return log, fmt.Errorf("cpu line not found in stat")
}

func main() {
	procRoot := os.Getenv("PROC_ROOT")
	if procRoot == "" {
		procRoot = "/proc"
	}
	nodeName := os.Getenv("NODE_NAME")
	if nodeName == "" {
		nodeName = "unknown-host"
	}

	prev, err := getCPUTicks(procRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading stats: %v\n", err)
		os.Exit(1)
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		curr, err := getCPUTicks(procRoot)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stats: %v\n", err)
			continue
		}

		prevIdle := prev.Idle + prev.Iowait
		currIdle := curr.Idle + curr.Iowait

		prevNonIdle := prev.User + prev.Nice + prev.System + prev.Irq + prev.Softirq + prev.Steal
		currNonIdle := curr.User + curr.Nice + curr.System + curr.Irq + curr.Softirq + curr.Steal

		prevTotal := prevIdle + prevNonIdle
		currTotal := currIdle + currNonIdle

		totalDiff := currTotal - prevTotal
		idleDiff := currIdle - prevIdle

		var cpuPercentage float64
		if totalDiff > 0 {
			cpuPercentage = float64(totalDiff-idleDiff) / float64(totalDiff) * 100
		}

		fmt.Printf("[Host: %s] CPU: %.1f%%\n", nodeName, cpuPercentage)

		prev = curr
	}
}
