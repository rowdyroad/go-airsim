package main

import (
	"fmt"
	"log"
	"time"

	"github.com/rowdyroad/go-airsim"
)

func main() {
	log.Println("=== AirSim Go Client Usage Example ===")

	// Create multirotor client
	client := airsim.NewMultirotorClient("127.0.0.1:41451", 30*time.Second)

	// Connect to server
	log.Println("Connecting to AirSim...")
	if err := client.Connect(); err != nil {
		log.Fatalf("Connection error: %v", err)
	}
	defer func() {
		_ = client.Disconnect()
	}()
	if err := client.ConfirmConnection(); err != nil {
		log.Fatalf("Connection confirmation error: %v", err)
	}

	// Get server version
	version, err := client.GetServerVersion()
	if err != nil {
		log.Printf("Server version error: %v", err)
	} else {
		log.Printf("Server version: %d", version)
	}

	// Enable API control
	log.Println("Enabling API control...")
	err = client.EnableApiControl(true, "")
	if err != nil {
		log.Printf("API control enable error: %v", err)
	}

	// Check if API control is enabled
	enabled, err := client.IsApiControlEnabled("")
	if err != nil {
		log.Printf("API control check error: %v", err)
	} else {
		log.Printf("API control enabled: %v\n", enabled)
	}

	// Arm the vehicle
	log.Println("Arming vehicle...")
	armed, err := client.ArmDisarm(true, "")
	if err != nil {
		log.Printf("Arming error: %v", err)
	} else {
		log.Printf("Arming successful: %v", armed)
	}

	// Perform takeoff
	fmt.Println("Performing takeoff...")
	success, err := client.Takeoff(20.0, "")
	if err != nil {
		log.Printf("Takeoff error: %v", err)
	} else {
		fmt.Printf("Takeoff successful: %v\n", success)
	}

	// Wait a bit
	time.Sleep(5 * time.Second)

	// Get position
	position, err := client.GetPosition("")
	if err != nil {
		log.Printf("Position error: %v", err)
	} else {
		fmt.Printf("Position: %s\n", airsim.FormatVector3r(position))
	}

	// Move to new position
	log.Println("Moving to position (10, 10, -10)...")
	yawMode := airsim.NewYawMode(false, 0)
	success, err = client.MoveToPosition(10, 10, -10, 5, 20, airsim.DrivetrainTypeMaxDegreeOfFreedom, yawMode, 10, 1, "")
	if err != nil {
		log.Printf("Movement error: %v", err)
	} else {
		log.Printf("Movement successful: %v\n", success)
	}

	// Wait for movement completion
	time.Sleep(10 * time.Second)

	// Get new position
	position, err = client.GetPosition("")
	if err != nil {
		log.Printf("Position error: %v", err)
	} else {
		log.Printf("New position: %s\n", airsim.FormatVector3r(position))
	}

	// Perform landing
	log.Println("Performing landing...")
	success, err = client.Land(20.0, "")
	if err != nil {
		log.Printf("Landing error: %v", err)
	} else {
		log.Printf("Landing successful: %v\n", success)
	}

	// Wait for landing completion
	time.Sleep(5 * time.Second)

	// Get final position
	position, err = client.GetPosition("")
	if err != nil {
		log.Printf("Position error: %v", err)
	} else {
		log.Printf("Final position: %s\n", airsim.FormatVector3r(position))
	}

	log.Println("=== Example completed ===")
	
	carExample()
	cameraExample()
	mathExample()
}

// Car usage example
func carExample() {
	log.Println("=== Car Usage Example ===")

	// Create car client
	client := airsim.NewCarClient("127.0.0.1:41451", 30*time.Second)

	// Connect to server
	err := client.Connect()
	if err != nil {
		log.Fatalf("Connection error: %v", err)
	}
	defer func() {
		_ = client.Disconnect()
	}()
	// Enable API control
	err = client.EnableApiControl(true, "")
	if err != nil {
		log.Printf("API control enable error: %v", err)
	}

	// Create car controls
	controls := airsim.NewCarControls()
	controls.Throttle = 0.5 // 50% throttle
	controls.Steering = 0.2 // slight right turn

	// Set controls
	err = client.SetCarControls(controls, "")
	if err != nil {
		log.Printf("Control setting error: %v", err)
	}

	// Wait a bit
	time.Sleep(2 * time.Second)

	// Get car state
	state, err := client.GetCarState("")
	if err != nil {
		log.Printf("State error: %v", err)
	} else {
		log.Printf("Speed: %.2f m/s\n", state.Speed)
		log.Printf("Gear: %d\n", state.Gear)
		log.Printf("RPM: %.0f RPM\n", state.Rpm)
	}

	// Stop the car
	controls.Throttle = 0.0
	controls.Brake = 1.0
	err = client.SetCarControls(controls, "")
	if err != nil {
		log.Printf("Stop error: %v", err)
	}

	log.Println("=== Car example completed ===")
}

// Camera usage example
func cameraExample() {
	log.Println("=== Camera Usage Example ===")

	client := airsim.NewVehicleClient("127.0.0.1:41451", 30*time.Second)

	err := client.Connect()
	if err != nil {
		log.Fatalf("Connection error: %v", err)
	}
	defer func() {
		_ = client.Disconnect()
	}()
	// Get camera information
	cameraInfo, err := client.GetCameraInfo("front_center")
	if err != nil {
		log.Printf("Camera info error: %v", err)
	} else {
		log.Printf("Camera field of view: %.2f degrees\n", cameraInfo.FOV)
		log.Printf("Camera position: %s\n", airsim.FormatVector3r(cameraInfo.Pose.Position))
	}

	// Create image request
	imageRequest := airsim.NewImageRequest("front_center", airsim.ImageTypeScene, false, true)

	// In real implementation there would be a call to get image here
	log.Printf("Image request: %+v\n", imageRequest)

	log.Println("=== Camera example completed ===")
}

// Mathematical operations example
func mathExample() {
	log.Println("=== Mathematical Operations Example ===")

	// Create vectors
	v1 := airsim.NewVector3r(1, 2, 3)
	v2 := airsim.NewVector3r(4, 5, 6)

	// Calculate distance between points
	distance := airsim.GetDistanceBetweenPoints(v1, v2)
	log.Printf("Distance between points: %.2f\n", distance)

	// Create quaternion
	q := airsim.NewQuaternionr(1, 0, 0, 0)

	// Convert to Euler angles
	pitch, roll, yaw := airsim.ToEulerianAngles(q)
	log.Printf("Euler angles: pitch=%.2f, roll=%.2f, yaw=%.2f\n", pitch, roll, yaw)

	// Convert back to quaternion
	q2 := airsim.ToQuaternion(pitch, roll, yaw)
	log.Printf("Quaternion: %s\n", airsim.FormatQuaternionr(q2))

	// Convert radians to degrees
	degrees := airsim.RadiansToDegrees(1.5708) // π/2
	log.Printf("90 degrees in radians: %.2f\n", degrees)

	log.Println("=== Mathematical operations example completed ===")
}
