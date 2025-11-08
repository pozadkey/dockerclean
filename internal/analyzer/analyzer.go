package analyzer

import (
	"context"
	"fmt"

	"github.com/fatih/color"
	"github.com/pozadkey/dockerclean/internal/docker"
	"golang.org/x/sys/unix"
)

type UsageReport struct {
	Total             float64
	Images            float64
	Containers        float64
	Volumes           float64
	BuildCache        float64
	UnusedImages      int
	StoppedContainers int
	OrphanedVolumes   int
}

func formatBytes(bytes float64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", bytes/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", bytes/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", bytes/KB)
	default:
		return fmt.Sprintf("%.0f B", bytes)
	}
}

func getDiskUsagePercent() (float64, error) {
	var stat unix.Statfs_t
	err := unix.Statfs("/", &stat)
	if err != nil {
		return 0, err
	}
	total := float64(stat.Blocks * uint64(stat.Bsize))
	free := float64(stat.Bfree * uint64(stat.Bsize))
	used := total - free
	return (used / total) * 100, nil
}

func AnalyzeDocker() (*UsageReport, error) {
	cli, err := docker.NewClient()
	if err != nil {
		return nil, err
	}

	if err := docker.Ping(cli); err != nil {
		return nil, err
	}

	ctx := context.Background()
	du, err := docker.DiskUsage(ctx, cli)
	if err != nil {
		return nil, err
	}

	var totalImagesSize, totalContainersSize, totalVolumesSize int64
	for _, img := range du.Images {
		totalImagesSize += img.Size
	}
	for _, c := range du.Containers {
		totalContainersSize += c.SizeRootFs
	}
	for _, vol := range du.Volumes {
		totalVolumesSize += vol.UsageData.Size
	}

	report := &UsageReport{
		Total:      float64(totalImagesSize + totalContainersSize + totalVolumesSize),
		Images:     float64(totalImagesSize),
		Containers: float64(totalContainersSize),
		Volumes:    float64(totalVolumesSize),
	}

	fmt.Println(color.New(color.Bold).Sprint("Docker analysis complete:"))

	green := color.New(color.FgGreen)
	yellow := color.New(color.FgYellow)
	red := color.New(color.FgRed)

	printField := func(name string, value float64) {
		if value == 0 {
			fmt.Printf("%-18s: %s\n", name, green.Sprintf("0 B"))
		} else {
			fmt.Printf("%-18s: %s\n", name, yellow.Sprintf("%s", formatBytes(value)))
		}
	}

	printField("Total", report.Total)
	printField("Images", report.Images)
	printField("Containers", report.Containers)
	printField("Volumes", report.Volumes)
	printField("BuildCache", report.BuildCache)

	if report.UnusedImages > 0 {
		fmt.Printf("%-18s: %s\n", "UnusedImages", yellow.Sprintf("%d", report.UnusedImages))
	} else {
		fmt.Printf("%-18s: %s\n", "UnusedImages", green.Sprintf("0"))
	}

	if report.StoppedContainers > 0 {
		fmt.Printf("%-18s: %s\n", "StoppedContainers", yellow.Sprintf("%d", report.StoppedContainers))
	} else {
		fmt.Printf("%-18s: %s\n", "StoppedContainers", green.Sprintf("0"))
	}

	if report.OrphanedVolumes > 0 {
		fmt.Printf("%-18s: %s\n", "OrphanedVolumes", yellow.Sprintf("%d", report.OrphanedVolumes))
	} else {
		fmt.Printf("%-18s: %s\n", "OrphanedVolumes", green.Sprintf("0"))
	}

	usagePercent, err := getDiskUsagePercent()
	if err == nil {
		switch {
		case usagePercent >= 90:
			fmt.Println(red.Sprintf("\nCRITICAL: System storage usage %.1f%% – take action!", usagePercent))
		case usagePercent >= 70:
			fmt.Println(yellow.Sprintf("\nWARNING: System storage usage %.1f%%", usagePercent))
		default:
			fmt.Println(green.Sprintf("\nSystem storage usage %.1f%%", usagePercent))
		}
	}

	return report, nil
}
