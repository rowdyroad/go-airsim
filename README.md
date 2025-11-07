# Go Client for AirSim

This is a Go implementation of a client for Microsoft AirSim - a platform for simulating autonomous vehicles.

## Features

- Full compatibility with Python AirSim client
- Support for multirotor and car vehicles
- Type-safe data structures
- Asynchronous and synchronous control methods
- Mathematical utilities for working with vectors and quaternions
- Support for cameras, lidars and other sensors

## Installation

```bash
go mod tidy
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    "time"
    "airsim"
)

func main() {
    // Create multirotor client
    client := airsim.NewMultirotorClient("127.0.0.1", 41451, 30*time.Second)

    // Connect to server
    err := client.Connect()
    if err != nil {
        log.Fatal(err)
    }
    defer client.Disconnect()

    // Enable API control
    client.EnableApiControl(true, "")

    // Perform takeoff
    success, err := client.Takeoff(20.0, "")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Takeoff successful: %v\n", success)

    // Move to position
    yawMode := airsim.NewYawMode(false, 0)
    success, err = client.MoveToPosition(10, 10, -10, 5, 20,
        airsim.DrivetrainTypeMaxDegreeOfFreedom, yawMode, 10, 1, "")

    // Perform landing
    success, err = client.Land(20.0, "")
}
```

## Main Types

### Vehicles

- `MultirotorClient` - for controlling drones
- `CarClient` - for controlling cars
- `VehicleClient` - base client for all vehicles

### Data Structures

- `Vector3r` - 3D vector
- `Quaternionr` - quaternion
- `Pose` - position and orientation
- `CarControls` - car control
- `CarState` - car state
- `ImageRequest` - image request
- `ImageResponse` - image response

## Usage Examples

### Multirotor Control

```go
client := airsim.NewMultirotorClient("127.0.0.1", 41451, 30*time.Second)
client.Connect()
defer client.Disconnect()

// Enable API control
client.EnableApiControl(true, "")

// Takeoff
success, err := client.Takeoff(20.0, "")

// Move to position
yawMode := airsim.NewYawMode(false, 0)
success, err = client.MoveToPosition(10, 10, -10, 5, 20,
    airsim.DrivetrainTypeMaxDegreeOfFreedom, yawMode, 10, 1, "")

// Move with given velocity
success, err = client.MoveByVelocity(5, 0, 0, 10,
    airsim.DrivetrainTypeMaxDegreeOfFreedom, yawMode, "")

// Landing
success, err = client.Land(20.0, "")
```

### Car Control

```go
client := airsim.NewCarClient("127.0.0.1", 41451, 30*time.Second)
client.Connect()
defer client.Disconnect()

// Enable API control
client.EnableApiControl(true, "")

// Create controls
controls := airsim.NewCarControls()
controls.Throttle = 0.5  // 50% throttle
controls.Steering = 0.2  // right turn

// Set controls
client.SetCarControls(controls, "")

// Get state
state, err := client.GetCarState("")
fmt.Printf("Speed: %.2f m/s\n", state.Speed)
```

### Camera Work

```go
client := airsim.NewVehicleClient("127.0.0.1", 41451, 30*time.Second)
client.Connect()
defer client.Disconnect()

// Get camera information
cameraInfo, err := client.SimGetCameraInfo("front_center")
fmt.Printf("Field of view: %.2f degrees\n", cameraInfo.FOV)

// Create image request
imageRequest := airsim.NewImageRequest("front_center",
    airsim.ImageTypeScene, false, true)
```

### Mathematical Operations

```go
// Create vectors
v1 := airsim.NewVector3r(1, 2, 3)
v2 := airsim.NewVector3r(4, 5, 6)

// Calculate distance
distance := airsim.GetDistanceBetweenPoints(v1, v2)

// Work with quaternions
q := airsim.NewQuaternionr(1, 0, 0, 0)
pitch, roll, yaw := airsim.ToEulerianAngles(q)

// Convert angles
degrees := airsim.RadiansToDegrees(1.5708)
```

## Utilities

### Formatting

```go
// Format vectors
fmt.Println(airsim.FormatVector3r(vector))

// Format quaternions
fmt.Println(airsim.FormatQuaternionr(quaternion))

// Format positions
fmt.Println(airsim.FormatPose(pose))
```

### Image Work

```go
// Convert float32 array to image
img := airsim.FloatArrayToImage(data, width, height)

// Convert uint8 array to image
img := airsim.Uint8ArrayToImage(data, width, height)

// Write image to file
airsim.WritePngFile("image.png", img)
```

## Constants

### Image Types

- `ImageTypeScene` - regular image
- `ImageTypeDepthPlanar` - depth map
- `ImageTypeSegmentation` - segmentation
- `ImageTypeSurfaceNormals` - surface normals
- `ImageTypeInfrared` - infrared image

### Drivetrain Types

- `DrivetrainTypeMaxDegreeOfFreedom` - maximum movement freedom
- `DrivetrainTypeForwardOnly` - forward only

### Landing States

- `LandedStateLanded` - on ground
- `LandedStateFlying` - in flight

## Error Handling

All methods return errors that should be handled:

```go
success, err := client.Takeoff(20.0, "")
if err != nil {
    log.Printf("Takeoff error: %v", err)
    return
}
if !success {
    log.Println("Takeoff failed")
    return
}
```

## Compatibility

This Go client is fully compatible with the Python AirSim client and supports all main functions:

- Vehicle control
- Sensor work (cameras, lidars, IMU, GPS)
- Simulation control
- Weather and time settings
- Safety systems

## License

This project is distributed under the same license as Microsoft AirSim.

## Contributing

Contributions to project development are welcome! Please create issues and pull requests to improve functionality.
