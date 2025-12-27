package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"cyanothece/internal/converter"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run examples/cli/main.go <image_file> [options]")
		fmt.Println("Options:")
		fmt.Println("  -quality=<0-100>    Quality level (default: auto)")
		fmt.Println("  -lossless           Use lossless compression")
		fmt.Println("  -width=<pixels>     Resize width")
		fmt.Println("  -height=<pixels>    Resize height")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	
	// Check if file exists
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		log.Fatalf("File does not exist: %s", inputFile)
	}

	// Read input file
	data, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	// Parse options
	options := converter.ConversionOptions{
		Quality: -1, // Auto-optimize
	}

	for i := 2; i < len(os.Args); i++ {
		arg := os.Args[i]
		if strings.HasPrefix(arg, "-quality=") {
			var quality float32
			if _, err := fmt.Sscanf(arg, "-quality=%f", &quality); err != nil {
				log.Fatalf("Invalid quality value: %s", arg)
			}
			options.Quality = quality
		} else if arg == "-lossless" {
			options.Lossless = true
		} else if strings.HasPrefix(arg, "-width=") {
			var width uint
			if _, err := fmt.Sscanf(arg, "-width=%d", &width); err != nil {
				log.Fatalf("Invalid width value: %s", arg)
			}
			options.ResizeWidth = width
		} else if strings.HasPrefix(arg, "-height=") {
			var height uint
			if _, err := fmt.Sscanf(arg, "-height=%d", &height); err != nil {
				log.Fatalf("Invalid height value: %s", arg)
			}
			options.ResizeHeight = height
		}
	}

	// Convert to WebP
	result, err := converter.ConvertToWebP(data, options)
	if err != nil {
		log.Fatalf("Conversion failed: %v", err)
	}

	// Generate output filename
	ext := filepath.Ext(inputFile)
	outputFile := strings.TrimSuffix(inputFile, ext) + ".webp"

	// Write output file
	if err := os.WriteFile(outputFile, result.Data, 0644); err != nil {
		log.Fatalf("Failed to write output file: %v", err)
	}

	// Print statistics
	fmt.Printf("✅ Conversion completed!\n")
	fmt.Printf("📁 Input:  %s (%s, %d bytes)\n", inputFile, result.Format, result.OriginalSize)
	fmt.Printf("📁 Output: %s (%d bytes)\n", outputFile, result.ConvertedSize)
	fmt.Printf("📊 Size:   %dx%d pixels\n", result.Width, result.Height)
	fmt.Printf("📉 Compression: %.1f%% size reduction\n", result.CompressionRate)
}