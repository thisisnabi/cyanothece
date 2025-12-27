package converter

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"

	"github.com/nfnt/resize"
)

type ConversionOptions struct {
	Quality      float32 // 0-100, -1 for auto-optimization
	Format       string  // "jpeg", "png", "webp" (webp will fallback to optimized jpeg)
	ResizeWidth  uint
	ResizeHeight uint
}

type ConversionResult struct {
	Data            []byte
	OriginalSize    int64
	ConvertedSize   int64
	CompressionRate float64
	Format          string
	OutputFormat    string
	Width           int
	Height          int
}

func ConvertToOptimized(data []byte, options ConversionOptions) (*ConversionResult, error) {
	// Decode the source image
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	originalSize := int64(len(data))
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Resize if requested
	if options.ResizeWidth > 0 || options.ResizeHeight > 0 {
		img = resize.Resize(options.ResizeWidth, options.ResizeHeight, img, resize.Lanczos3)
		bounds = img.Bounds()
		width = bounds.Dx()
		height = bounds.Dy()
	}

	var outputData []byte
	var outputFormat string

	// Determine target format (fallback WebP to optimized JPEG)
	targetFormat := options.Format
	if targetFormat == "" || targetFormat == "webp" {
		targetFormat = "jpeg" // Fallback to highly optimized JPEG
	}

	switch targetFormat {
	case "jpeg", "jpg":
		quality := options.Quality
		if quality < 0 {
			// Auto-optimize quality based on image characteristics
			quality = optimizeQuality(img, format)
		}

		var buf bytes.Buffer
		opts := &jpeg.Options{Quality: int(quality)}
		if err := jpeg.Encode(&buf, img, opts); err != nil {
			return nil, fmt.Errorf("failed to encode JPEG: %w", err)
		}
		outputData = buf.Bytes()
		outputFormat = "jpeg"

	case "png":
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, fmt.Errorf("failed to encode PNG: %w", err)
		}
		outputData = buf.Bytes()
		outputFormat = "png"

	default:
		return nil, fmt.Errorf("unsupported output format: %s", targetFormat)
	}

	convertedSize := int64(len(outputData))
	compressionRate := (1.0 - float64(convertedSize)/float64(originalSize)) * 100

	return &ConversionResult{
		Data:            outputData,
		OriginalSize:    originalSize,
		ConvertedSize:   convertedSize,
		CompressionRate: compressionRate,
		Format:          format,
		OutputFormat:    outputFormat,
		Width:           width,
		Height:          height,
	}, nil
}

// Legacy function name for compatibility
func ConvertToWebP(data []byte, options ConversionOptions) (*ConversionResult, error) {
	options.Format = "jpeg" // Use optimized JPEG instead of WebP
	return ConvertToOptimized(data, options)
}

// optimizeQuality determines the best quality setting based on image characteristics
func optimizeQuality(img image.Image, format string) float32 {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	pixelCount := width * height

	// Base quality based on format
	var baseQuality float32
	switch format {
	case "jpeg":
		baseQuality = 85 // JPEG is already compressed, use high quality
	case "png":
		baseQuality = 90 // PNG is lossless, preserve quality
	case "gif":
		baseQuality = 80 // GIF has limited colors, medium quality is fine
	default:
		baseQuality = 85
	}

	// Adjust based on image size
	if pixelCount > 2000000 { // > 2MP
		baseQuality -= 5 // Reduce quality for large images to minimize size
	} else if pixelCount < 100000 { // < 0.1MP
		baseQuality += 5 // Increase quality for small images
	}

	// Analyze image complexity (simplified)
	complexity := analyzeImageComplexity(img)
	if complexity > 0.7 {
		baseQuality -= 5 // High complexity, reduce quality
	} else if complexity < 0.3 {
		baseQuality += 5 // Low complexity, can afford higher quality
	}

	// Ensure quality is within valid range
	if baseQuality > 95 {
		baseQuality = 95
	}
	if baseQuality < 60 {
		baseQuality = 60
	}

	return baseQuality
}

// analyzeImageComplexity provides a simple complexity analysis
func analyzeImageComplexity(img image.Image) float32 {
	bounds := img.Bounds()
	
	// Sample every 10th pixel to analyze complexity
	var variations int
	var totalSamples int
	
	for y := bounds.Min.Y; y < bounds.Max.Y; y += 10 {
		for x := bounds.Min.X; x < bounds.Max.X; x += 10 {
			if x+10 < bounds.Max.X && y+10 < bounds.Max.Y {
				c1 := img.At(x, y)
				c2 := img.At(x+10, y)
				c3 := img.At(x, y+10)
				
				if colorDifference(c1, c2) > 30 || colorDifference(c1, c3) > 30 {
					variations++
				}
				totalSamples++
			}
		}
	}
	
	if totalSamples == 0 {
		return 0.5
	}
	
	return float32(variations) / float32(totalSamples)
}

// colorDifference calculates a simple color difference
func colorDifference(c1, c2 color.Color) float64 {
	r1, g1, b1, _ := c1.RGBA()
	r2, g2, b2, _ := c2.RGBA()
	
	dr := float64(r1>>8) - float64(r2>>8)
	dg := float64(g1>>8) - float64(g2>>8)
	db := float64(b1>>8) - float64(b2>>8)
	
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

// DetectImageFormat attempts to detect the image format from data
func DetectImageFormat(data []byte) (string, error) {
	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	return format, err
}

// ValidateImage checks if the provided data is a valid image
func ValidateImage(data []byte) error {
	r := bytes.NewReader(data)
	
	// Try to decode as different formats
	formats := []struct {
		name string
		decode func(io.Reader) (image.Image, error)
	}{
		{"jpeg", jpeg.Decode},
		{"png", png.Decode},
		{"gif", gif.Decode},
	}
	
	for _, fmt := range formats {
		r.Seek(0, 0)
		if _, err := fmt.decode(r); err == nil {
			return nil
		}
	}
	
	return fmt.Errorf("unsupported image format")
}