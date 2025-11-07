package airsim

import (
	"bufio"
	"fmt"
	"net"
	"time"

	"github.com/vmihailenco/msgpack/v5"
)

const (
	Request  = 0
	Response = 1
	Notify   = 2
)

// VehicleClient represents a client for vehicle control
type VehicleClient struct {
	address   string
	timeout   time.Duration
	connected bool
	conn      net.Conn
	reader    *bufio.Reader
	writer    *bufio.Writer
	messageId int
}

// NewVehicleClient creates a new vehicle client
func NewVehicleClient(address string, timeout time.Duration) *VehicleClient {
	return &VehicleClient{
		address: address,
		timeout: timeout,
		connected: false,
	}
}

// Connect establishes connection with AirSim server
func (vc *VehicleClient) Connect() error {
	conn, err := net.DialTimeout("tcp", vc.address, vc.timeout)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %v", vc.address, err)
	}
	vc.conn = conn
	vc.reader = bufio.NewReader(conn)
	vc.writer = bufio.NewWriter(conn)
	vc.connected = true

	// Test connection with ping
	_, err = vc.Ping()
	if err != nil {
		_ = vc.Disconnect()
		return fmt.Errorf("ping failed: %v", err)
	}
	return nil
}

// Disconnect closes the connection
func (vc *VehicleClient) Disconnect() error {
	vc.connected = false
	if vc.conn != nil {
		return vc.conn.Close()
	}
	return nil
}

// call performs RPC call to AirSim server using msgpack
func (vc *VehicleClient) call(method string, resp any, args ...any) error {
	if !vc.connected {
		return fmt.Errorf("client not connected")
	}
	requestId := vc.messageId
	vc.messageId++
	if args == nil {
		args = make([]any, 0)
	}
	request := []any{
		Request,
		requestId,
		method,
		args,
	}
	encoder := msgpack.NewEncoder(vc.writer)
	if err := encoder.Encode(request); err != nil {
		return fmt.Errorf("failed to encode request: %v", err)
	}
	_ = vc.writer.Flush()

	decoder := msgpack.NewDecoder(vc.reader)
	decoder.UseLooseInterfaceDecoding(true)
	decoder.UsePreallocateValues(true)
	response := []any{}
	if err := decoder.Decode(&response); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}
	if response[0].(int64) != Response {
		return fmt.Errorf("unexpected response type: %v", response[0])
	}
	switch id := response[1].(type) {
	case int64:
		if id != int64(requestId) {
			return fmt.Errorf("unexpected message id: %v", id)
		}
	case uint64:
		if id != uint64(requestId) {
			return fmt.Errorf("unexpected message id: %v", id)
		}
	default:
		return fmt.Errorf("unexpected message id type: %T", response[1])
	}
	if response[2] != nil {
		return fmt.Errorf("error: %v", response[2].(string))
	}
	if resp != nil {
		data, err := msgpack.Marshal(response[3])
		if err != nil {
			return err
		}
		if err = msgpack.Unmarshal(data, resp); err != nil {
			return err
		}
	}
	return nil
}

// Reset resets the vehicle to its original starting state
func (vc *VehicleClient) Reset() error {
	err := vc.call("reset", nil)
	return err
}

// Ping checks connection with the server
func (vc *VehicleClient) Ping() (bool, error) {
	var result bool
	if err := vc.call("ping", &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetClientVersion returns client version
func (vc *VehicleClient) GetClientVersion() int {
	return 1 // synchronized with C++ client
}

// GetServerVersion returns server version
func (vc *VehicleClient) GetServerVersion() (int, error) {
	var result int64
	err := vc.call("getServerVersion", &result)
	if err != nil {
		return 0, err
	}
	return int(result), nil
}

// GetMinRequiredServerVersion returns minimum required server version
func (vc *VehicleClient) GetMinRequiredServerVersion() int {
	return 1 // synchronized with C++ client
}

// GetMinRequiredClientVersion returns minimum required client version
func (vc *VehicleClient) GetMinRequiredClientVersion() (int, error) {
	var result int64
	err := vc.call("getMinRequiredClientVersion", &result)
	if err != nil {
		return 0, err
	}
	return int(result), nil
}

// EnableApiControl enables or disables API control
func (vc *VehicleClient) EnableApiControl(isEnabled bool, vehicleName string) error {
	return vc.call("enableApiControl", nil, isEnabled, vehicleName)
}

// IsApiControlEnabled checks if API control is enabled
func (vc *VehicleClient) IsApiControlEnabled(vehicleName string) (bool, error) {
	var result bool
	err := vc.call("isApiControlEnabled", &result, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// ArmDisarm arms or disarms the vehicle
func (vc *VehicleClient) ArmDisarm(arm bool, vehicleName string) (bool, error) {
	var result bool
	err := vc.call("armDisarm", &result, arm, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// Pause pauses the simulation
func (vc *VehicleClient) Pause(isPaused bool) error {
	return vc.call("simPause", nil, isPaused)
}

// IsPause checks if simulation is paused
func (vc *VehicleClient) IsPause() (bool, error) {
	var result bool
	err := vc.call("simIsPause", &result)
	if err != nil {
		return false, err
	}
	return result, nil
}

// ContinueForTime continues simulation for specified time
func (vc *VehicleClient) ContinueForTime(seconds float64) error {
	return vc.call("simContinueForTime", nil, seconds)
}

// ContinueForFrames continues simulation for specified number of frames
func (vc *VehicleClient) ContinueForFrames(nFrames int) error {
	return vc.call("simContinueForFrames", nil, nFrames)
}

// SetTimeOfDay sets time of day
func (vc *VehicleClient) SetTimeOfDay(isEnabled bool, startDatetime string, isStartDatetimeDst bool, celestialClockSpeed float64, updateIntervalSeconds float64, moveSun bool) error {
	return vc.call("simSetTimeOfDay", nil, isEnabled, startDatetime, isStartDatetimeDst, celestialClockSpeed, updateIntervalSeconds, moveSun)
}

// EnableWeather enables weather
func (vc *VehicleClient) EnableWeather(enable bool) error {
	return vc.call("simEnableWeather", nil, enable)
}

// SetWeatherParameter sets weather parameter
func (vc *VehicleClient) SetWeatherParameter(param WeatherParameter, val float64) error {
	return vc.call("simSetWeatherParameter", nil, param, val)
}

// PrintLogMessage prints message to simulation log
func (vc *VehicleClient) PrintLogMessage(message, messageParam string, severity int) error {
	err := vc.call("simPrintLogMessage", nil, message, messageParam, severity)
	return err
}

// GetCameraInfo gets camera information
func (vc *VehicleClient) GetCameraInfo(cameraName string) (*CameraInfo, error) {
	var result *CameraInfo
	err := vc.call("simGetCameraInfo", &result, cameraName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SetCameraPose sets camera position
func (vc *VehicleClient) SetCameraPose(cameraName string, pose *Pose) error {
	err := vc.call("simSetCameraPose", nil, cameraName, pose)
	return err
}

// SetCameraFov sets camera field of view
func (vc *VehicleClient) SetCameraFov(cameraName string, fovDegrees float64) error {
	err := vc.call("simSetCameraFov", nil, cameraName, fovDegrees)
	return err
}

// SpawnObject spawns object
func (vc *VehicleClient) SpawnObject(objectName, loadableObjectName string, pose *Pose, scale *Vector3r) (bool, error) {
	var result bool
	err := vc.call("simSpawnObject", &result, objectName, loadableObjectName, pose, scale)
	if err != nil {
		return false, err
	}
	return result, nil
}

// DestroyObject destroys object
func (vc *VehicleClient) DestroyObject(objectName string) (bool, error) {
	var result bool
	err := vc.call("simDestroyObject", &result, objectName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// GetHomeGeoPoint gets home geographic point
func (vc *VehicleClient) GetHomeGeoPoint(vehicleName string) (*GeoPoint, error) {
	var result *GeoPoint
	err := vc.call("getHomeGeoPoint", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ConfirmConnection confirms connection
func (vc *VehicleClient) ConfirmConnection() error {
	if ok, err := vc.Ping(); err != nil {
		return err
	} else if !ok {
		return fmt.Errorf("ping failed")
	}
	serverVer, err := vc.GetServerVersion()
	if err != nil {
		return err
	}
	clientVer := vc.GetClientVersion()
	serverMinVer := vc.GetMinRequiredServerVersion()
	clientMinVer, err := vc.GetMinRequiredClientVersion()
	if err != nil {
		return err
	}
	if serverVer < serverMinVer {
		return fmt.Errorf("AirSim server is of older version and not supported by this client")
	}
	if clientVer < clientMinVer {
		return fmt.Errorf("AirSim client is of older version and not supported by this server")
	}
	return nil
}

// SetSimLightIntensity sets light intensity
func (vc *VehicleClient) SetLightIntensity(lightName string, intensity float64) (bool, error) {
	var result bool
	err := vc.call("simSetLightIntensity", &result, lightName, intensity)
	if err != nil {
		return false, err
	}
	return result, nil
}

// SwapTextures performs runtime texture swap
func (vc *VehicleClient) SwapTextures(tags string, texID, componentID, materialID int) ([]string, error) {
	var result []string
	err := vc.call("simSwapTextures", &result, tags, texID, componentID, materialID)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SetObjectMaterial sets material for object
func (vc *VehicleClient) SetObjectMaterial(objectName, materialName string, componentID int) (bool, error) {
	var result bool
	err := vc.call("simSetObjectMaterial", &result, objectName, materialName, componentID)
	if err != nil {
		return false, err
	}
	return result, nil
}

// SetObjectMaterialFromTexture sets material from texture path
func (vc *VehicleClient) SetObjectMaterialFromTexture(objectName, texturePath string, componentID int) (bool, error) {
	var result bool
	err := vc.call("simSetObjectMaterialFromTexture", &result, objectName, texturePath, componentID)
	if err != nil {
		return false, err
	}
	return result, nil
}

// GetImage gets a single image
func (vc *VehicleClient) GetImage(cameraName string, imageType ImageType, vehicleName string, external bool) ([]byte, error) {
	var result string
	err := vc.call("simGetImage", &result, cameraName, imageType, vehicleName, external)
	if err != nil {
		return nil, err
	}
	return []byte(result), nil
}

// GetImages gets multiple images
func (vc *VehicleClient) GetImages(requests []ImageRequest, vehicleName string, external bool) ([]ImageResponse, error) {
	var result []ImageResponse
	err := vc.call("simGetImages", &result, requests, vehicleName, external)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CinemAirSim methods
func (vc *VehicleClient) GetPresetLensSettings(cameraName, vehicleName string, external bool) (string, error) {
	var result string
	err := vc.call("simGetPresetLensSettings", &result, cameraName, vehicleName, external)
	if err != nil {
		return "", err
	}
	return result, nil
}
func (vc *VehicleClient) GetLensSettings(cameraName, vehicleName string, external bool) (string, error) {
	var result string
	err := vc.call("simGetLensSettings", &result, cameraName, vehicleName, external)
	if err != nil {
		return "", err
	}
	return result, nil
}
func (vc *VehicleClient) SetPresetLensSettings(presetLensSettings, cameraName, vehicleName string, external bool) error {
	return vc.call("simSetPresetLensSettings", nil, presetLensSettings, cameraName, vehicleName, external)
}

func (vc *VehicleClient) GetPresetFilmbackSettings(cameraName, vehicleName string, external bool) (string, error) {
	var result string
	err := vc.call("simGetPresetFilmbackSettings", &result, cameraName, vehicleName, external)
	if err != nil {
		return "", err
	}
	return result, nil
}

func (vc *VehicleClient) SetPresetFilmbackSettings(presetFilmbackSettings, cameraName, vehicleName string, external bool) error {
	return vc.call("simSetPresetFilmbackSettings", nil, presetFilmbackSettings, cameraName, vehicleName, external)
}

func (vc *VehicleClient) GetFilmbackSettings(cameraName, vehicleName string, external bool) (string, error) {
	var result string
	err := vc.call("simGetFilmbackSettings", &result, cameraName, vehicleName, external)
	if err != nil {
		return "", err
	}
	return result, nil
}

func (vc *VehicleClient) GetFocalLength(cameraName, vehicleName string, external bool) (float64, error) {
	var result float64
	err := vc.call("simGetFocalLength", &result, cameraName, vehicleName, external)
	if err != nil {
		return 0, err
	}
	return result, nil
}

func (vc *VehicleClient) SetFocalLength(focalLength float64, cameraName, vehicleName string, external bool) error {
	return vc.call("simSetFocalLength", nil, focalLength, cameraName, vehicleName, external)
}

func (vc *VehicleClient) EnableManualFocus(enable bool, cameraName, vehicleName string, external bool) error {
	return vc.call("simEnableManualFocus", nil, enable, cameraName, vehicleName, external)
}

func (vc *VehicleClient) GetFocusDistance(cameraName, vehicleName string, external bool) (float64, error) {
	var result float64
	err := vc.call("simGetFocusDistance", &result, cameraName, vehicleName, external)
	if err != nil {
		return 0, err
	}
	return result, nil
}

func (vc *VehicleClient) SetFocusDistance(focusDistance float64, cameraName, vehicleName string, external bool) error {
	return vc.call("simSetFocusDistance", nil, focusDistance, cameraName, vehicleName, external)
}

func (vc *VehicleClient) GetFocusAperture(cameraName, vehicleName string, external bool) (float64, error) {
	var result float64
	err := vc.call("simGetFocusAperture", &result, cameraName, vehicleName, external)
	if err != nil {
		return 0, err
	}
	return result, nil
}

func (vc *VehicleClient) SetFocusAperture(focusAperture float64, cameraName, vehicleName string, external bool) error {
	return vc.call("simSetFocusAperture", nil, focusAperture, cameraName, vehicleName, external)
}

func (vc *VehicleClient) EnableFocusPlane(enable bool, cameraName, vehicleName string, external bool) error {
	return vc.call("simEnableFocusPlane", nil, enable, cameraName, vehicleName, external)
}

func (vc *VehicleClient) GetCurrentFieldOfView(cameraName, vehicleName string, external bool) (float64, error) {
	var result float64
	err := vc.call("simGetCurrentFieldOfView", &result, cameraName, vehicleName, external)
	if err != nil {
		return 0, err
	}
	return result, nil
}

// TestLineOfSightToPoint tests line of sight to point
func (vc *VehicleClient) TestLineOfSightToPoint(point *GeoPoint, vehicleName string) (bool, error) {
	var result bool
	err := vc.call("simTestLineOfSightToPoint", &result, point, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// TestLineOfSightBetweenPoints tests line of sight between two points
func (vc *VehicleClient) TestLineOfSightBetweenPoints(point1, point2 *GeoPoint) (bool, error) {
	var result bool
	err := vc.call("simTestLineOfSightBetweenPoints", &result, point1, point2)
	if err != nil {
		return false, err
	}
	return result, nil
}

// GetWorldExtents gets world extents
func (vc *VehicleClient) GetWorldExtents() ([]GeoPoint, error) {
	var result []GeoPoint
	err := vc.call("simGetWorldExtents", &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// RunConsoleCommand runs console command
func (vc *VehicleClient) RunConsoleCommand(command string) (bool, error) {
	var result bool
	err := vc.call("simRunConsoleCommand", &result, command)
	if err != nil {
		return false, err
	}
	return result, nil
}

// GetMeshPositionVertexBuffers gets static meshes
func (vc *VehicleClient) GetMeshPositionVertexBuffers() ([]MeshPositionVertexBuffersResponse, error) {
	var result []MeshPositionVertexBuffersResponse
	err := vc.call("simGetMeshPositionVertexBuffers", &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetCollisionInfo gets collision info
func (vc *VehicleClient) GetCollisionInfo(vehicleName string) (*CollisionInfo, error) {
	var result CollisionInfo
	err := vc.call("simGetCollisionInfo", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// SetVehiclePose sets vehicle pose
func (vc *VehicleClient) SetVehiclePose(pose *Pose, ignoreCollision bool, vehicleName string) error {
	return vc.call("simSetVehiclePose", nil, pose, ignoreCollision, vehicleName)
}

// GetVehiclePose gets vehicle pose
func (vc *VehicleClient) GetVehiclePose(vehicleName string) (*Pose, error) {
	var result Pose
	err := vc.call("simGetVehiclePose", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// SetTraceLine sets trace line properties
func (vc *VehicleClient) SetTraceLine(colorRGBA []float64, thickness float64, vehicleName string) error {
	return vc.call("simSetTraceLine", nil, colorRGBA, thickness, vehicleName)
}

// GetObjectPose gets object pose
func (vc *VehicleClient) GetObjectPose(objectName string) (*Pose, error) {
	var result Pose
	err := vc.call("simGetObjectPose", &result, objectName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// SetObjectPose sets object pose
func (vc *VehicleClient) SetObjectPose(objectName string, pose *Pose, teleport bool) (bool, error) {
	var result bool
	err := vc.call("simSetObjectPose", &result, objectName, pose, teleport)
	if err != nil {
		return false, err
	}
	return result, nil
}

// GetObjectScale gets object scale
func (vc *VehicleClient) GetObjectScale(objectName string) (*Vector3r, error) {
	var result Vector3r
	err := vc.call("simGetObjectScale", &result, objectName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// SetObjectScale sets object scale
func (vc *VehicleClient) SetObjectScale(objectName string, scaleVector *Vector3r) (bool, error) {
	var result bool
	err := vc.call("simSetObjectScale", &result, objectName, scaleVector)
	if err != nil {
		return false, err
	}
	return result, nil
}

// ListSceneObjects lists scene objects
func (vc *VehicleClient) ListSceneObjects(nameRegex string) ([]string, error) {
	var result []string
	err := vc.call("simListSceneObjects", &result, nameRegex)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// LoadLevel loads a level
func (vc *VehicleClient) LoadLevel(levelName string) (bool, error) {
	var result bool
	err := vc.call("simLoadLevel", &result, levelName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// ListAssets lists all assets
func (vc *VehicleClient) ListAssets() ([]string, error) {
	var result []string
	err := vc.call("simListAssets", &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SetSegmentationObjectID sets segmentation ID
func (vc *VehicleClient) SetSegmentationObjectID(meshName string, objectID int, isNameRegex bool) (bool, error) {
	var result bool
	err := vc.call("simSetSegmentationObjectID", &result, meshName, objectID, isNameRegex)
	if err != nil {
		return false, err
	}
	return result, nil
}

// GetSegmentationObjectID gets segmentation ID
func (vc *VehicleClient) GetSegmentationObjectID(meshName string) (int, error) {
	var result int64
	err := vc.call("simGetSegmentationObjectID", &result, meshName)
	if err != nil {
		return 0, err
	}
	return int(result), nil
}

// AddDetectionFilterMeshName adds detection filter
func (vc *VehicleClient) AddDetectionFilterMeshName(cameraName string, imageType ImageType,
	meshName, vehicleName string, external bool) error {
	return vc.call("simAddDetectionFilterMeshName", nil, cameraName, imageType, meshName, vehicleName, external)
}

// SetDetectionFilterRadius sets detection radius
func (vc *VehicleClient) SetDetectionFilterRadius(cameraName string, imageType ImageType,
	radiusCm int, vehicleName string, external bool) error {
	return vc.call("simSetDetectionFilterRadius", nil, cameraName, imageType, radiusCm, vehicleName, external)
}

// ClearDetectionMeshNames clears detection mesh names
func (vc *VehicleClient) ClearDetectionMeshNames(cameraName string, imageType ImageType,
	vehicleName string, external bool) error {
	return vc.call("simClearDetectionMeshNames", nil, cameraName, imageType, vehicleName, external)
}

// GetDetections gets detections
func (vc *VehicleClient) GetDetections(cameraName string, imageType ImageType,
	vehicleName string, external bool) ([]DetectionInfo, error) {
	var result []DetectionInfo
	err := vc.call("simGetDetections", &result, cameraName, imageType, vehicleName, external)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetDistortionParams gets distortion parameters
func (vc *VehicleClient) GetDistortionParams(cameraName, vehicleName string, external bool) ([]float64, error) {
	var result []float64
	err := vc.call("simGetDistortionParams", &result, cameraName, vehicleName, external)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SetDistortionParams sets distortion parameters
func (vc *VehicleClient) SetDistortionParams(cameraName string, distortionParams map[string]float64,
	vehicleName string, external bool) error {
	for paramName, value := range distortionParams {
		if err := vc.SetDistortionParam(cameraName, paramName, value, vehicleName, external); err != nil {
			return err
		}
	}
	return nil
}

// SetDistortionParam sets single distortion parameter
func (vc *VehicleClient) SetDistortionParam(cameraName, paramName string, value float64,
	vehicleName string, external bool) error {
	return vc.call("simSetDistortionParam", nil, cameraName, paramName, value, vehicleName, external)
}

// GetGroundTruthKinematics gets ground truth kinematics
func (vc *VehicleClient) GetGroundTruthKinematics(vehicleName string) (*KinematicsState, error) {
	var result KinematicsState
	err := vc.call("simGetGroundTruthKinematics", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// SetKinematics sets kinematics state
func (vc *VehicleClient) SetKinematics(state *KinematicsState, ignoreCollision bool, vehicleName string) error {
	return vc.call("simSetKinematics", nil, state, ignoreCollision, vehicleName)
}

// GetGroundTruthEnvironment gets ground truth environment
func (vc *VehicleClient) GetGroundTruthEnvironment(vehicleName string) (*EnvironmentState, error) {
	var result EnvironmentState
	err := vc.call("simGetGroundTruthEnvironment", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Sensor APIs
func (vc *VehicleClient) GetImuData(imuName, vehicleName string) (*ImuData, error) {
	var result ImuData
	err := vc.call("getImuData", &result, imuName, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (vc *VehicleClient) GetBarometerData(barometerName, vehicleName string) (*BarometerData, error) {
	var result BarometerData
	err := vc.call("getBarometerData", &result, barometerName, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (vc *VehicleClient) GetMagnetometerData(magnetometerName, vehicleName string) (*MagnetometerData, error) {
	var result MagnetometerData
	err := vc.call("getMagnetometerData", &result, magnetometerName, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (vc *VehicleClient) GetGpsData(gpsName, vehicleName string) (*GpsData, error) {
	var result GpsData
	err := vc.call("getGpsData", &result, gpsName, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (vc *VehicleClient) GetDistanceSensorData(distanceSensorName, vehicleName string) (*DistanceSensorData, error) {
	var result DistanceSensorData
	err := vc.call("getDistanceSensorData", &result, distanceSensorName, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (vc *VehicleClient) GetLidarData(lidarName, vehicleName string) (*LidarData, error) {
	var result LidarData
	err := vc.call("getLidarData", &result, lidarName, vehicleName)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetLidarSegmentation is deprecated, use GetLidarData instead
func (vc *VehicleClient) GetLidarSegmentation(lidarName, vehicleName string) ([]int, error) {
	fmt.Println("Warning: simGetLidarSegmentation API is deprecated, use getLidarData() API instead")
	lidarData, err := vc.GetLidarData(lidarName, vehicleName)
	if err != nil {
		return nil, err
	}
	return lidarData.Segmentation, nil
}

// Plotting APIs
func (vc *VehicleClient) FlushPersistentMarkers() error {
	return vc.call("simFlushPersistentMarkers", nil)
}

func (vc *VehicleClient) PlotPoints(points []Vector3r, colorRGBA []float64, size, duration float64, isPersistent bool) error {
	return vc.call("simPlotPoints", nil, points, colorRGBA, size, duration, isPersistent)
}

func (vc *VehicleClient) PlotLineStrip(points []Vector3r, colorRGBA []float64, thickness, duration float64, isPersistent bool) error {
	return vc.call("simPlotLineStrip", nil, points, colorRGBA, thickness, duration, isPersistent)
}

func (vc *VehicleClient) PlotLineList(points []Vector3r, colorRGBA []float64, thickness, duration float64, isPersistent bool) error {
	return vc.call("simPlotLineList", nil, points, colorRGBA, thickness, duration, isPersistent)
}

func (vc *VehicleClient) PlotArrows(pointsStart, pointsEnd []Vector3r, colorRGBA []float64,
	thickness, arrowSize, duration float64, isPersistent bool) error {
	return vc.call("simPlotArrows", nil, pointsStart, pointsEnd, colorRGBA, thickness, arrowSize, duration, isPersistent)
}

func (vc *VehicleClient) PlotStrings(strings []string, positions []Vector3r, scale float64,
	colorRGBA []float64, duration float64) error {
	return vc.call("simPlotStrings", nil, strings, positions, scale, colorRGBA, duration)
}

func (vc *VehicleClient) PlotTransforms(poses []Pose, scale, thickness, duration float64, isPersistent bool) error {
	return vc.call("simPlotTransforms", nil, poses, scale, thickness, duration, isPersistent)
}

func (vc *VehicleClient) PlotTransformsWithNames(poses []Pose, names []string, tfScale, tfThickness,
	textScale float64, textColorRGBA []float64, duration float64) error {
	return vc.call("simPlotTransformsWithNames", nil, poses, names, tfScale, tfThickness, textScale, textColorRGBA, duration)
}

// CancelLastTask cancels previous async task
func (vc *VehicleClient) CancelLastTask(vehicleName string) error {
	return vc.call("cancelLastTask", nil, vehicleName)
}

// Recording APIs
func (vc *VehicleClient) StartRecording() error {
	return vc.call("startRecording", nil)
}

func (vc *VehicleClient) StopRecording() error {
	return vc.call("stopRecording", nil)
}

func (vc *VehicleClient) IsRecording() (bool, error) {
	var result bool
	err := vc.call("isRecording", &result)
	if err != nil {
		return false, err
	}
	return result, nil
}

// SetWind sets simulated wind
func (vc *VehicleClient) SetWind(wind *Vector3r) error {
	return vc.call("simSetWind", nil, wind)
}

// CreateVoxelGrid creates voxel grid
func (vc *VehicleClient) CreateVoxelGrid(position *Vector3r, x, y, z int, res float64, of string) (bool, error) {
	var result bool
	err := vc.call("simCreateVoxelGrid", &result, position, x, y, z, res, of)
	if err != nil {
		return false, err
	}
	return result, nil
}

// AddVehicle adds new vehicle via RPC
func (vc *VehicleClient) AddVehicle(vehicleName, vehicleType string, pose *Pose, pawnPath string) (bool, error) {
	var result bool
	err := vc.call("simAddVehicle", &result, vehicleName, vehicleType, pose, pawnPath)
	if err != nil {
		return false, err
	}
	return result, nil
}

// ListVehicles lists current vehicles
func (vc *VehicleClient) ListVehicles() ([]string, error) {
	var result []string
	err := vc.call("listVehicles", &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetSettingsString gets settings string
func (vc *VehicleClient) GetSettingsString() (string, error) {
	var result string
	err := vc.call("getSettingsString", &result)
	if err != nil {
		return "", err
	}
	return result, nil
}
