package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lrstanley/go-ytdlp"
)

// ANSI Color Codes
const (
	colorReset    = "\033[0m"
	colorCyan     = "\033[38;2;0;225;255m"   // Cyan
	colorPink     = "\033[38;2;255;105;180m" // Pink
	colorDarkGray = "\033[38;2;60;60;60m"    // Gray for remaining/undownloaded progress bar
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter video URL: ")

	url, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading input: %v\n", err)
		return
	}

	url = strings.TrimSpace(url)
	if url == "" {
		fmt.Println("URL cannot be empty.")
		return
	}

	ytdlp.MustInstall(context.TODO(), nil)

	// 💡 To change color to pink, set this variable to colorPink:
	activeColor := colorCyan

	var startTime time.Time
	var totalBytes int64

	dl := ytdlp.New().
		FormatSort("res,ext:mp4:m4a").
		RecodeVideo("mp4").
		Output("%(extractor)s - %(title)s.%(ext)s").
		ProgressFunc(50*time.Millisecond, func(p ytdlp.ProgressUpdate) {
			if startTime.IsZero() {
				startTime = time.Now()
			}

			if p.TotalBytes > 0 {
				totalBytes = int64(p.TotalBytes)
			}

			downloaded := int64(p.DownloadedBytes)
			if totalBytes <= 0 {
				return
			}

			// Calculate download progress ratio
			ratio := float64(downloaded) / float64(totalBytes)
			if ratio > 1.0 {
				ratio = 1.0
			}

			// Calculate download speed
			elapsed := time.Since(startTime).Seconds()
			var speedKB float64
			if elapsed > 0 {
				speedKB = (float64(downloaded) / 1024) / elapsed
			}

			// Build progress bar line (width of 25 characters)
			width := 25
			filled := int(ratio * float64(width))
			if filled > width {
				filled = width
			}
			unfilled := width - filled

			barStr := activeColor + strings.Repeat("━", filled) + colorDarkGray + strings.Repeat("━", unfilled) + colorReset

			dlMB := float64(downloaded) / (1024 * 1024)
			totalMB := float64(totalBytes) / (1024 * 1024)

			// Print on a single inline line (\r to return to line start and \033[K to clear remaining line contents)
			fmt.Printf("\r\033[K%sDownloading%s %3.0f%% %s (%.1f/%.1f MB, %.0f kB/s)",
				activeColor, colorReset,
				ratio*100,
				barStr,
				dlMB, totalMB,
				speedKB,
			)
		})

	fmt.Println()

	_, err = dl.Run(context.TODO(), url)
	if err != nil {
		fmt.Printf("\nDownload failed: %v\n", err)
		return
	}

	// Print fully completed bar at the end of the download
	if totalBytes > 0 {
		barStr := activeColor + strings.Repeat("━", 25) + colorReset
		totalMB := float64(totalBytes) / (1024 * 1024)
		fmt.Printf("\r\033[K%sDownloading%s 100%% %s (%.1f/%.1f MB)\n",
			activeColor, colorReset,
			barStr,
			totalMB, totalMB,
		)
	}

	fmt.Println("Download completed successfully!")
}
