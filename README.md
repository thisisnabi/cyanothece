# Image Optimization Service

A high-performance Go service for optimizing images with maximum quality and minimal file size.

## Features

- Convert images (JPEG, PNG, GIF, BMP) to optimized formats
- Automatic quality optimization for minimal file size  
- Smart compression based on image characteristics
- Image resizing capabilities with high-quality algorithms
- RESTful API
- Pure Go implementation (no CGO dependencies)

## Quick Start

**✅ Go has been successfully installed!**

### 1. Build the service:
```bash
go build -o image-service.exe main.go
```

### 2. Run the service:
```bash
.\image-service.exe
```

The service will start on port 8080.

### 3. Test the service:
```bash
# Health check
curl http://localhost:8080/health

# Service info  
curl http://localhost:8080/
```

## API Endpoints

### POST /convert
Convert and optimize an image.

**Parameters:**
- `image` (file): The image file to convert
- `quality` (optional, int): Quality level (0-100, default: auto-optimized)
- `format` (optional): Output format: "jpeg", "png", "webp" (defaults to optimized JPEG)
- `resize_width` (optional, int): Target width for resizing
- `resize_height` (optional, int): Target height for resizing

**Response:**
- Optimized image in requested format
- `X-Conversion-Stats` header with compression statistics

### GET /health
Health check endpoint.

### GET /
Service information and API documentation.

## Usage Examples

### Convert with auto-optimization:
```bash
curl -X POST -F "image=@photo.jpg" http://localhost:8080/convert > optimized.jpg
```

### Convert with specific quality:
```bash
curl -X POST -F "image=@photo.jpg" -F "quality=85" http://localhost:8080/convert > quality85.jpg
```

### Convert to PNG:
```bash
curl -X POST -F "image=@photo.jpg" -F "format=png" http://localhost:8080/convert > converted.png
```

### Convert and resize:
```bash
curl -X POST -F "image=@photo.jpg" -F "resize_width=800" -F "resize_height=600" http://localhost:8080/convert > resized.jpg
```

## Smart Optimization Features

🧠 **Intelligent Quality Selection**: Analyzes image complexity and format to determine optimal quality settings

📏 **Content-Aware Compression**: Adjusts compression based on image dimensions and characteristics  

🎯 **Format-Specific Optimization**: Different strategies for JPEG vs PNG vs other formats

📊 **Detailed Statistics**: Returns compression ratios and processing information

⚡ **High Performance**: Pure Go implementation with efficient image processing

## Configuration

Environment variables:
- `PORT`: Server port (default: 8080)
- `MAX_UPLOAD_SIZE`: Maximum upload size in MB (default: 10)

## Development

### Running in development:
```bash
go run main.go
```

### Running tests:
```bash
go run test-client.go  # (when service is running)
```

### Building for production:
```bash
go build -ldflags="-w -s" -o image-service.exe main.go
```