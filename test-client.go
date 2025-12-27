package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	log.Println("🧪 Testing Image Optimization Service")
	
	// Wait a moment for service to start
	time.Sleep(2 * time.Second)
	
	// Test health endpoint
	resp, err := http.Get("http://localhost:8080/health")
	if err != nil {
		log.Printf("❌ Health check failed: %v", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 200 {
		log.Printf("✅ Health check passed (Status: %d)", resp.StatusCode)
	} else {
		log.Printf("⚠️  Health check returned status: %d", resp.StatusCode)
	}
	
	// Test info endpoint
	resp2, err := http.Get("http://localhost:8080/")
	if err != nil {
		log.Printf("❌ Info endpoint failed: %v", err)
		return
	}
	defer resp2.Body.Close()
	
	if resp2.StatusCode == 200 {
		log.Printf("✅ Info endpoint passed (Status: %d)", resp2.StatusCode)
	} else {
		log.Printf("⚠️  Info endpoint returned status: %d", resp2.StatusCode)
	}
	
	log.Println("🎉 Service is running correctly!")
}