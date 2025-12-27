package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cyanothece/internal/config"
	"cyanothece/internal/converter"
)

type ImageHandler struct {
	config *config.Config
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

type InfoResponse struct {
	Service     string    `json:"service"`
	Version     string    `json:"version"`
	Timestamp   time.Time `json:"timestamp"`
	Endpoints   []string  `json:"endpoints"`
	MaxFileSize string    `json:"max_file_size"`
}

type ConversionStats struct {
	OriginalSize    int64   `json:"original_size"`
	ConvertedSize   int64   `json:"converted_size"`
	CompressionRate float64 `json:"compression_rate"`
	Format          string  `json:"original_format"`
	Width           int     `json:"width"`
	Height          int     `json:"height"`
	ProcessingTime  string  `json:"processing_time"`
}

func NewImageHandler(cfg *config.Config) *ImageHandler {
	return &ImageHandler{config: cfg}
}

func (h *ImageHandler) ConvertImage(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Parse multipart form
	if err := r.ParseMultipartForm(h.config.MaxUploadSize); err != nil {
		h.sendError(w, http.StatusBadRequest, "Failed to parse form", err.Error())
		return
	}

	// Get the image file
	file, header, err := r.FormFile("image")
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "No image file provided", "Please provide an image file with the 'image' field")
		return
	}
	defer file.Close()

	// Check file size
	if header.Size > h.config.MaxUploadSize {
		h.sendError(w, http.StatusBadRequest, "File too large", fmt.Sprintf("Maximum file size is %d MB", h.config.MaxUploadSize/(1024*1024)))
		return
	}

	// Read file data
	data, err := io.ReadAll(file)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to read file", err.Error())
		return
	}

	// Validate image format
	if err := converter.ValidateImage(data); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid image format", "Supported formats: JPEG, PNG, GIF, BMP")
		return
	}

	// Parse conversion options
	options, err := h.parseConversionOptions(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid conversion options", err.Error())
		return
	}

	// Convert to optimized format
	result, err := converter.ConvertToWebP(data, options)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Conversion failed", err.Error())
		return
	}

	// Prepare response headers
	contentType := "image/jpeg"
	fileExt := "jpg"
	if result.OutputFormat == "png" {
		contentType = "image/png"
		fileExt = "png"
	} else if result.OutputFormat == "webp" {
		contentType = "image/webp"
		fileExt = "webp"
	}
	
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(result.Data)))
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.%s\"", 
		strings.TrimSuffix(header.Filename, "."+result.Format), fileExt))

	// Add conversion statistics headers
	stats := ConversionStats{
		OriginalSize:    result.OriginalSize,
		ConvertedSize:   result.ConvertedSize,
		CompressionRate: result.CompressionRate,
		Format:          result.Format,
		Width:           result.Width,
		Height:          result.Height,
		ProcessingTime:  time.Since(start).String(),
	}

	if statsJSON, err := json.Marshal(stats); err == nil {
		w.Header().Set("X-Conversion-Stats", string(statsJSON))
	}

	// Write the WebP image data
	w.WriteHeader(http.StatusOK)
	w.Write(result.Data)
}

func (h *ImageHandler) parseConversionOptions(r *http.Request) (converter.ConversionOptions, error) {
	options := converter.ConversionOptions{
		Quality: -1, // Auto-optimize by default
		Format:  "jpeg", // Default to optimized JPEG
	}

	// Parse quality
	if qualityStr := r.FormValue("quality"); qualityStr != "" {
		quality, err := strconv.ParseFloat(qualityStr, 32)
		if err != nil || quality < 0 || quality > 100 {
			return options, fmt.Errorf("quality must be a number between 0 and 100")
		}
		options.Quality = float32(quality)
	}

	// Parse output format
	if formatStr := r.FormValue("format"); formatStr != "" {
		switch formatStr {
		case "jpeg", "jpg", "png", "webp":
			options.Format = formatStr
		default:
			return options, fmt.Errorf("format must be one of: jpeg, jpg, png, webp")
		}
	}

	// Parse resize dimensions
	if widthStr := r.FormValue("resize_width"); widthStr != "" {
		width, err := strconv.ParseUint(widthStr, 10, 32)
		if err != nil || width <= 0 {
			return options, fmt.Errorf("resize_width must be a positive integer")
		}
		options.ResizeWidth = uint(width)
	}

	if heightStr := r.FormValue("resize_height"); heightStr != "" {
		height, err := strconv.ParseUint(heightStr, 10, 32)
		if err != nil || height <= 0 {
			return options, fmt.Errorf("resize_height must be a positive integer")
		}
		options.ResizeHeight = uint(height)
	}

	return options, nil
}

func (h *ImageHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"service":   "webp-converter",
	})
}

func (h *ImageHandler) Info(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	info := InfoResponse{
		Service:     "WebP Image Conversion Service",
		Version:     "1.0.0",
		Timestamp:   time.Now(),
		MaxFileSize: fmt.Sprintf("%d MB", h.config.MaxUploadSize/(1024*1024)),
		Endpoints: []string{
			"POST /convert - Convert image to WebP",
			"GET /health - Health check",
			"GET / - Service information",
		},
	}
	
	json.NewEncoder(w).Encode(info)
}

func (h *ImageHandler) sendError(w http.ResponseWriter, statusCode int, error, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := ErrorResponse{
		Error:   error,
		Message: message,
	}
	
	json.NewEncoder(w).Encode(response)
}