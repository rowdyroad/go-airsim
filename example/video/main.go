package main

import (
	"log"
	"runtime"
	"time"

	"airsim"

	"gocv.io/x/gocv"
)

func main() {
	runtime.LockOSThread()
	// Create a client for working with AirSim
	client := airsim.NewVehicleClient("127.0.0.1", 41451, 30*time.Second)
	err := client.Connect()
	if err != nil {
		log.Fatalf("Connection error: %v", err)
	}
	defer client.Disconnect()

	// Enable API control
	err = client.EnableApiControl(false, "")
	if err != nil {
		log.Fatalf("Error enabling API control: %v", err)
	}

	// Request image from camera 0 (usually "0" is the front camera)
	requests := []airsim.ImageRequest{
		{
			CameraName:    "0",
			ImageType:     airsim.ImageTypeScene,
			PixelsAsFloat: false,
			Compress:      true,
		},
	}

	window := gocv.NewWindow("AirSim Camera")
	defer window.Close()

	for {
		// Get images
		responses, err := client.GetImages(requests, "", false)
		if err != nil {
			log.Printf("Error getting image: %v", err)
			time.Sleep(1 * time.Second)
			continue
		}
		if len(responses) == 0 || len(responses[0].ImageDataUint8) == 0 {
			log.Println("Empty image response")
			time.Sleep(1 * time.Second)
			continue
		}

		// Decode JPEG data into GoCV matrix
		imgMat, err := gocv.IMDecode(responses[0].ImageDataUint8, gocv.IMReadColor)
		if err != nil {
			log.Printf("Error decoding image: %v", err)
			time.Sleep(1 * time.Second)
			continue
		}
		if imgMat.Empty() {
			log.Println("Empty image after decoding")
			time.Sleep(1 * time.Second)
			continue
		}

		// Show image
		window.IMShow(imgMat)
		if window.WaitKey(1) == 27 { // ESC to exit
			break
		}
		imgMat.Close()
	}
}
