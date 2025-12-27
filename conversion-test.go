package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"cyanothece/internal/converter"
)

func main() {
	log.Println("🧪 Image Conversion Test Suite")
	log.Println("================================")

	// Create test images first
	if err := createTestImages(); err != nil {
		log.Fatalf("Failed to create test images: %v", err)
	}

	// Wait for service to be ready
	log.Println("⏳ Waiting for service to be ready...")
	time.Sleep(2 * time.Second)

	// Test the conversion endpoints
	testConversions()

	// Test direct conversion (without HTTP)
	testDirectConversion()

	log.Println("✅ All tests completed!")
}

func createTestImages() error {
	log.Println("🎨 Creating test images...")

	// Create a test JPEG image
	if err := createTestJPEG("test-high-quality.jpg", 800, 600, 95); err != nil {
		return err
	}

	// Create a test PNG image
	if err := createTestPNG("test-transparent.png", 400, 300); err != nil {
		return err
	}

	// Create a large test image
	if err := createTestJPEG("test-large.jpg", 2000, 1500, 90); err != nil {
		return err
	}

	log.Println("✅ Test images created successfully")
	return nil
}

func createTestJPEG(filename string, width, height, quality int) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	
	// Create a gradient pattern
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r := uint8(x * 255 / width)
			g := uint8(y * 255 / height)
			b := uint8((x + y) * 255 / (width + height))
			img.Set(x, y, color.RGBA{r, g, b, 255})
		}
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	opts := &jpeg.Options{Quality: quality}
	return jpeg.Encode(file, img, opts)
}

func createTestPNG(filename string, width, height int) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	
	// Create a checkerboard pattern with transparency
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if (x/20+y/20)%2 == 0 {
				img.Set(x, y, color.RGBA{255, 0, 0, 200}) // Semi-transparent red
			} else {
				img.Set(x, y, color.RGBA{0, 255, 0, 100}) // Semi-transparent green
			}
		}
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, img)
}

func testConversions() {
	log.Println("🔄 Testing HTTP conversion endpoints...")

	tests := []struct {
		inputFile   string
		quality     string
		format      string
		description string
	}{
		{"test-high-quality.jpg", "", "jpeg", "Auto-optimized JPEG"},
		{"test-high-quality.jpg", "95", "jpeg", "High quality JPEG (95)"},
		{"test-high-quality.jpg", "75", "jpeg", "Medium quality JPEG (75)"},
		{"test-high-quality.jpg", "", "png", "JPEG to PNG conversion"},
		{"test-transparent.png", "", "jpeg", "PNG to JPEG conversion"},
		{"test-large.jpg", "80", "jpeg", "Large image optimization"},
	}

	for i, test := range tests {
		log.Printf("📸 Test %d: %s", i+1, test.description)
		
		outputFile := fmt.Sprintf("result_%d_%s.%s", i+1, 
			filepath.Base(test.inputFile[:len(test.inputFile)-4]), 
			getFileExtension(test.format))

		if err := convertImageViaHTTP(test.inputFile, outputFile, test.quality, test.format); err != nil {
			log.Printf("❌ Failed: %v", err)
		} else {
			showCompressionStats(test.inputFile, outputFile)
		}
	}
}

func testDirectConversion() {
	log.Println("🔧 Testing direct conversion (without HTTP)...")
	
	// Test direct conversion using the converter package
	data, err := os.ReadFile("test-high-quality.jpg")
	if err != nil {
		log.Printf("❌ Failed to read test file: %v", err)
		return
	}

	options := converter.ConversionOptions{
		Quality: -1, // Auto-optimize
		Format:  "jpeg",
	}

	result, err := converter.ConvertToWebP(data, options)
	if err != nil {
		log.Printf("❌ Direct conversion failed: %v", err)
		return
	}

	outputFile := "direct-conversion-result.jpg"
	if err := os.WriteFile(outputFile, result.Data, 0644); err != nil {
		log.Printf("❌ Failed to save direct conversion result: %v", err)
		return
	}

	log.Printf("✅ Direct conversion successful!")
	log.Printf("   📊 Original: %d bytes", result.OriginalSize)
	log.Printf("   📊 Converted: %d bytes", result.ConvertedSize)
	log.Printf("   📊 Compression: %.1f%% size reduction", result.CompressionRate)
	log.Printf("   📊 Dimensions: %dx%d", result.Width, result.Height)
	log.Printf("   📊 Format: %s → %s", result.Format, result.OutputFormat)
}

func convertImageViaHTTP(inputFile, outputFile, quality, format string) error {
	// Check if service is running
	resp, err := http.Get("http://localhost:8080/health")
	if err != nil {
		return fmt.Errorf("service not running: %v", err)
	}
	resp.Body.Close()

	// Open input file
	file, err := os.Open(inputFile)
	if err != nil {
		return err
	}
	defer file.Close()

	// Create multipart form
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add image file
	part, err := writer.CreateFormFile("image", inputFile)
	if err != nil {
		return err
	}

	fileData, err := os.ReadFile(inputFile)
	if err != nil {
		return err
	}
	part.Write(fileData)

	// Add quality parameter if specified
	if quality != "" {
		writer.WriteField("quality", quality)
	}

	// Add format parameter
	if format != "" {
		writer.WriteField("format", format)
	}

	writer.Close()

	// Make request
	req, err := http.NewRequest("POST", "http://localhost:8080/convert", &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err = client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("conversion failed with status: %d", resp.StatusCode)
	}

	// Save result
	output, err := os.Create(outputFile)
	if err != nil {
		return err
	}
	defer output.Close()

	buf.Reset()
	buf.ReadFrom(resp.Body)
	output.Write(buf.Bytes())

	// Print conversion stats from headers
	if stats := resp.Header.Get("X-Conversion-Stats"); stats != "" {
		log.Printf("   📊 Stats: %s", stats)
	}

	return nil
}

func showCompressionStats(inputFile, outputFile string) {
	inputInfo, err1 := os.Stat(inputFile)
	outputInfo, err2 := os.Stat(outputFile)
	
	if err1 != nil || err2 != nil {
		log.Printf("   ⚠️  Could not get file stats")
		return
	}

	inputSize := inputInfo.Size()
	outputSize := outputInfo.Size()
	compression := (1.0 - float64(outputSize)/float64(inputSize)) * 100

	log.Printf("   📊 %s: %d bytes → %s: %d bytes", 
		inputFile, inputSize, outputFile, outputSize)
	log.Printf("   📉 Compression: %.1f%% size reduction", compression)
}

func getFileExtension(format string) string {
	switch format {
	case "jpeg", "jpg":
		return "jpg"
	case "png":
		return "png"
	case "webp":
		return "webp"
	default:
		return "jpg"
	}
}