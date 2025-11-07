package airsim

import (
	"math"
)

// ImageType represents image types
type ImageType int

const (
	ImageTypeScene               ImageType = 0
	ImageTypeDepthPlanar         ImageType = 1
	ImageTypeDepthPerspective    ImageType = 2
	ImageTypeDepthVis            ImageType = 3
	ImageTypeDisparityNormalized ImageType = 4
	ImageTypeSegmentation        ImageType = 5
	ImageTypeSurfaceNormals      ImageType = 6
	ImageTypeInfrared            ImageType = 7
	ImageTypeOpticalFlow         ImageType = 8
	ImageTypeOpticalFlowVis      ImageType = 9
)

// DrivetrainType represents drivetrain types
type DrivetrainType int

const (
	DrivetrainTypeMaxDegreeOfFreedom DrivetrainType = 0
	DrivetrainTypeForwardOnly        DrivetrainType = 1
)

// LandedState represents landing state
type LandedState int

const (
	LandedStateLanded LandedState = 0
	LandedStateFlying LandedState = 1
)

// WeatherParameter represents weather parameters
type WeatherParameter int

const (
	WeatherParameterRain        WeatherParameter = 0
	WeatherParameterRoadwetness WeatherParameter = 1
	WeatherParameterSnow        WeatherParameter = 2
	WeatherParameterRoadSnow    WeatherParameter = 3
	WeatherParameterMapleLeaf   WeatherParameter = 4
	WeatherParameterRoadLeaf    WeatherParameter = 5
	WeatherParameterDust        WeatherParameter = 6
	WeatherParameterFog         WeatherParameter = 7
	WeatherParameterEnabled     WeatherParameter = 8
)

// Vector2r represents a 2D vector
type Vector2r struct {
	XVal float64 `msgpack:"x_val"`
	YVal float64 `msgpack:"y_val"`
}

// NewVector2r creates a new Vector2r
func NewVector2r(x, y float64) *Vector2r {
	return &Vector2r{
		XVal: x,
		YVal: y,
	}
}

// Vector3r represents a 3D vector
type Vector3r struct {
	XVal float64 `msgpack:"x_val"`
	YVal float64 `msgpack:"y_val"`
	ZVal float64 `msgpack:"z_val"`
}

// NewVector3r creates a new Vector3r
func NewVector3r(x, y, z float64) *Vector3r {
	return &Vector3r{
		XVal: x,
		YVal: y,
		ZVal: z,
	}
}

// NanVector3r returns a Vector3r with NaN values
func NanVector3r() *Vector3r {
	return &Vector3r{
		XVal: math.NaN(),
		YVal: math.NaN(),
		ZVal: math.NaN(),
	}
}

// Quaternionr represents a quaternion
type Quaternionr struct {
	WVal float64 `msgpack:"w_val"`
	XVal float64 `msgpack:"x_val"`
	YVal float64 `msgpack:"y_val"`
	ZVal float64 `msgpack:"z_val"`
}

// NewQuaternionr creates a new Quaternionr
func NewQuaternionr(w, x, y, z float64) *Quaternionr {
	return &Quaternionr{
		WVal: w,
		XVal: x,
		YVal: y,
		ZVal: z,
	}
}

// Pose represents position and orientation
type Pose struct {
	Position    *Vector3r    `msgpack:"position"`
	Orientation *Quaternionr `msgpack:"orientation"`
}

// NewPose creates a new Pose
func NewPose(position *Vector3r, orientation *Quaternionr) *Pose {
	return &Pose{
		Position:    position,
		Orientation: orientation,
	}
}

// CollisionInfo represents collision information
type CollisionInfo struct {
	HasCollided      bool      `msgpack:"has_collided"`
	Normal           *Vector3r `msgpack:"normal"`
	ImpactPoint      *Vector3r `msgpack:"impact_point"`
	Position         *Vector3r `msgpack:"position"`
	PenetrationDepth float64   `msgpack:"penetration_depth"`
	TimeStamp        uint64    `msgpack:"time_stamp"`
	ObjectName       string    `msgpack:"object_name"`
	ObjectID         int       `msgpack:"object_id"`
}

// NewCollisionInfo creates a new CollisionInfo
func NewCollisionInfo() *CollisionInfo {
	return &CollisionInfo{
		HasCollided:      false,
		Normal:           NewVector3r(0, 0, 0),
		ImpactPoint:      NewVector3r(0, 0, 0),
		Position:         NewVector3r(0, 0, 0),
		PenetrationDepth: 0,
		TimeStamp:        0,
		ObjectName:       "",
		ObjectID:         0,
	}
}

// CameraInfo represents camera information
type CameraInfo struct {
	Pose             *Pose     `msgpack:"pose"`
	FOV              float64   `msgpack:"fov"`
	ProjectionMatrix []float64 `msgpack:"projection_matrix"`
}

// NewCameraInfo creates a new CameraInfo
func NewCameraInfo() *CameraInfo {
	return &CameraInfo{
		Pose:             NewPose(NewVector3r(0, 0, 0), NewQuaternionr(1, 0, 0, 0)),
		FOV:              90.0,
		ProjectionMatrix: make([]float64, 16),
	}
}

// ImageRequest represents an image request
type ImageRequest struct {
	CameraName    string    `msgpack:"camera_name"`
	ImageType     ImageType `msgpack:"image_type"`
	PixelsAsFloat bool      `msgpack:"pixels_as_float"`
	Compress      bool      `msgpack:"compress"`
}

// NewImageRequest creates a new ImageRequest
func NewImageRequest(cameraName string, imageType ImageType, pixelsAsFloat, compress bool) *ImageRequest {
	return &ImageRequest{
		CameraName:    cameraName,
		ImageType:     imageType,
		PixelsAsFloat: pixelsAsFloat,
		Compress:      compress,
	}
}

// ImageResponse represents an image response
type ImageResponse struct {
	CameraName     string      `msgpack:"camera_name"`
	ImageType      ImageType   `msgpack:"image_type"`
	PixelsAsFloat  bool        `msgpack:"pixels_as_float"`
	Compress       bool        `msgpack:"compress"`
	Width          uint32      `msgpack:"width"`
	Height         uint32      `msgpack:"height"`
	ImageDataUint8 []uint8     `msgpack:"image_data_uint8"`
	ImageDataFloat []float32   `msgpack:"image_data_float"`
	TimeStamp      uint64      `msgpack:"time_stamp"`
	Message        string      `msgpack:"message"`
	Pose           *Pose       `msgpack:"pose"`
	CameraInfo     *CameraInfo `msgpack:"camera_info"`
}

// NewImageResponse creates a new ImageResponse
func NewImageResponse() *ImageResponse {
	return &ImageResponse{
		CameraName:     "",
		ImageType:      ImageTypeScene,
		PixelsAsFloat:  false,
		Compress:       false,
		Width:          0,
		Height:         0,
		ImageDataUint8: make([]uint8, 0),
		ImageDataFloat: make([]float32, 0),
		TimeStamp:      0,
		Message:        "",
		Pose:           NewPose(NewVector3r(0, 0, 0), NewQuaternionr(1, 0, 0, 0)),
		CameraInfo:     NewCameraInfo(),
	}
}

// LidarData represents lidar data
type LidarData struct {
	PointCloud   []float32 `msgpack:"point_cloud"`
	TimeStamp    uint64    `msgpack:"time_stamp"`
	Pose         *Pose     `msgpack:"pose"`
	Segmentation []int     `msgpack:"segmentation"`
}

// NewLidarData creates a new LidarData
func NewLidarData() *LidarData {
	return &LidarData{
		PointCloud: make([]float32, 0),
		TimeStamp:  0,
		Pose:       NewPose(NewVector3r(0, 0, 0), NewQuaternionr(1, 0, 0, 0)),
	}
}

// GeoPoint represents a geographic point
type GeoPoint struct {
	Latitude  float64 `msgpack:"latitude"`
	Longitude float64 `msgpack:"longitude"`
	Altitude  float64 `msgpack:"altitude"`
}

// NewGeoPoint creates a new GeoPoint
func NewGeoPoint(lat, lon, alt float64) *GeoPoint {
	return &GeoPoint{
		Latitude:  lat,
		Longitude: lon,
		Altitude:  alt,
	}
}

// YawMode represents yaw mode
type YawMode struct {
	IsRate    bool    `msgpack:"is_rate"`
	YawOrRate float64 `msgpack:"yaw_or_rate"`
}

// NewYawMode creates a new YawMode
func NewYawMode(isRate bool, yawOrRate float64) *YawMode {
	return &YawMode{
		IsRate:    isRate,
		YawOrRate: yawOrRate,
	}
}

// VehicleState represents vehicle state
type VehicleState struct {
	Collision           *CollisionInfo   `msgpack:"collision"`
	KinematicsEstimated *KinematicsState `msgpack:"kinematics_estimated"`
	GpsLocation         *GeoPoint        `msgpack:"gps_location"`
	Timestamp           uint64           `msgpack:"timestamp"`
	LandedState         LandedState      `msgpack:"landed_state"`
	RCData              *RCData          `msgpack:"rc_data"`
	Ready               bool             `msgpack:"ready"`
	ReadyMessage        string           `msgpack:"ready_message"`
	CanArm              bool             `msgpack:"can_arm"`
}

// NewVehicleState creates a new VehicleState
func NewVehicleState() *VehicleState {
	return &VehicleState{
		Collision:           NewCollisionInfo(),
		KinematicsEstimated: NewKinematicsState(),
		GpsLocation:         NewGeoPoint(0, 0, 0),
		Timestamp:           0,
		LandedState:         LandedStateLanded,
		RCData:              NewRCData(),
		Ready:               false,
		ReadyMessage:        "",
		CanArm:              false,
	}
}

// MultirotorState represents multirotor state
type MultirotorState struct {
	Collision           *CollisionInfo   `msgpack:"collision"`
	KinematicsEstimated *KinematicsState `msgpack:"kinematics_estimated"`
	GpsLocation         *GeoPoint        `msgpack:"gps_location"`
	Timestamp           uint64           `msgpack:"timestamp"`
	LandedState         LandedState      `msgpack:"landed_state"`
	RCData              *RCData          `msgpack:"rc_data"`
	Ready               bool             `msgpack:"ready"`
	ReadyMessage        string           `msgpack:"ready_message"`
	CanArm              bool             `msgpack:"can_arm"`
}

// NewMultirotorState creates a new MultirotorState
func NewMultirotorState() *MultirotorState {
	return &MultirotorState{
		Collision:           NewCollisionInfo(),
		KinematicsEstimated: NewKinematicsState(),
		GpsLocation:         NewGeoPoint(0, 0, 0),
		Timestamp:           0,
		LandedState:         LandedStateLanded,
		RCData:              NewRCData(),
		Ready:               false,
		ReadyMessage:        "",
		CanArm:              false,
	}
}

// KinematicsState represents kinematics state
type KinematicsState struct {
	Position            *Vector3r    `msgpack:"position"`
	Orientation         *Quaternionr `msgpack:"orientation"`
	LinearVelocity      *Vector3r    `msgpack:"linear_velocity"`
	AngularVelocity     *Vector3r    `msgpack:"angular_velocity"`
	LinearAcceleration  *Vector3r    `msgpack:"linear_acceleration"`
	AngularAcceleration *Vector3r    `msgpack:"angular_acceleration"`
}

// NewKinematicsState creates a new KinematicsState
func NewKinematicsState() *KinematicsState {
	return &KinematicsState{
		Position:            NewVector3r(0, 0, 0),
		Orientation:         NewQuaternionr(1, 0, 0, 0),
		LinearVelocity:      NewVector3r(0, 0, 0),
		AngularVelocity:     NewVector3r(0, 0, 0),
		LinearAcceleration:  NewVector3r(0, 0, 0),
		AngularAcceleration: NewVector3r(0, 0, 0),
	}
}

// RCData represents RC data
type RCData struct {
	Timestamp uint64  `msgpack:"timestamp"`
	Pitch     float64 `msgpack:"pitch"`
	Roll      float64 `msgpack:"roll"`
	Throttle  float64 `msgpack:"throttle"`
	Yaw       float64 `msgpack:"yaw"`
	LeftZ     float64 `msgpack:"left_z"`
	RightZ    float64 `msgpack:"right_z"`
	Switches  uint64  `msgpack:"switches"`
	VendorID  string  `msgpack:"vendor_id"`
	IsValid   bool    `msgpack:"is_valid"`
}

// NewRCData creates a new RCData
func NewRCData() *RCData {
	return &RCData{
		Timestamp: 0,
		Pitch:     0,
		Roll:      0,
		Throttle:  0,
		Yaw:       0,
		LeftZ:     0,
		RightZ:    0,
		Switches:  0,
		VendorID:  "",
		IsValid:   false,
	}
}

// ImuData represents IMU data
type ImuData struct {
	TimeStamp          uint64       `msgpack:"time_stamp"`
	Orientation        *Quaternionr `msgpack:"orientation"`
	AngularVelocity    *Vector3r    `msgpack:"angular_velocity"`
	LinearAcceleration *Vector3r    `msgpack:"linear_acceleration"`
}

// NewImuData creates a new ImuData
func NewImuData() *ImuData {
	return &ImuData{
		TimeStamp:          0,
		Orientation:        NewQuaternionr(1, 0, 0, 0),
		AngularVelocity:    NewVector3r(0, 0, 0),
		LinearAcceleration: NewVector3r(0, 0, 0),
	}
}

// BarometerData represents barometer data
type BarometerData struct {
	TimeStamp uint64  `msgpack:"time_stamp"`
	Altitude  float64 `msgpack:"altitude"`
	Pressure  float64 `msgpack:"pressure"`
	Qnh       float64 `msgpack:"qnh"`
}

// NewBarometerData creates a new BarometerData
func NewBarometerData() *BarometerData {
	return &BarometerData{
		TimeStamp: 0,
		Altitude:  0,
		Pressure:  0,
		Qnh:       0,
	}
}

// MagnetometerData represents magnetometer data
type MagnetometerData struct {
	TimeStamp               uint64    `msgpack:"time_stamp"`
	MagneticFieldBody       *Vector3r `msgpack:"magnetic_field_body"`
	MagneticFieldCovariance []float64 `msgpack:"magnetic_field_covariance"`
}

// NewMagnetometerData creates a new MagnetometerData
func NewMagnetometerData() *MagnetometerData {
	return &MagnetometerData{
		TimeStamp:               0,
		MagneticFieldBody:       NewVector3r(0, 0, 0),
		MagneticFieldCovariance: make([]float64, 9),
	}
}

// DistanceSensorData represents distance sensor data
type DistanceSensorData struct {
	TimeStamp   uint64  `msgpack:"time_stamp"`
	Distance    float64 `msgpack:"distance"`
	MinDistance float64 `msgpack:"min_distance"`
	MaxDistance float64 `msgpack:"max_distance"`
}

// NewDistanceSensorData creates a new DistanceSensorData
func NewDistanceSensorData() *DistanceSensorData {
	return &DistanceSensorData{
		TimeStamp:   0,
		Distance:    0,
		MinDistance: 0,
		MaxDistance: 0,
	}
}

// PidGains represents PID controller gains
type PidGains struct {
	Kp float64 `msgpack:"kp"`
	Ki float64 `msgpack:"ki"`
	Kd float64 `msgpack:"kd"`
}

// NewPidGains creates a new PidGains
func NewPidGains(kp, ki, kd float64) *PidGains {
	return &PidGains{
		Kp: kp,
		Ki: ki,
		Kd: kd,
	}
}

// RotorState represents rotor state
type RotorState struct {
	TimeStamp            uint64  `msgpack:"time_stamp"`
	RotorSpeed           float64 `msgpack:"rotor_speed"`
	RotorDirection       int     `msgpack:"rotor_direction"`
	RotorThrust          float64 `msgpack:"rotor_thrust"`
	RotorControlFiltered float64 `msgpack:"rotor_control_filtered"`
}

// NewRotorState creates a new RotorState
func NewRotorState() *RotorState {
	return &RotorState{
		TimeStamp:            0,
		RotorSpeed:           0,
		RotorDirection:       0,
		RotorThrust:          0,
		RotorControlFiltered: 0,
	}
}

// SafetyEval represents safety evaluation
type SafetyEval struct {
	ViolationType int    `msgpack:"violation_type"`
	Message       string `msgpack:"message"`
	TimeStamp     uint64 `msgpack:"time_stamp"`
}

// NewSafetyEval creates a new SafetyEval
func NewSafetyEval() *SafetyEval {
	return &SafetyEval{
		ViolationType: 0,
		Message:       "",
		TimeStamp:     0,
	}
}

// CarControls represents car controls
type CarControls struct {
	Throttle      float64 `msgpack:"throttle"`
	Steering      float64 `msgpack:"steering"`
	Brake         float64 `msgpack:"brake"`
	Handbrake     bool    `msgpack:"handbrake"`
	IsManualGear  bool    `msgpack:"is_manual_gear"`
	ManualGear    int     `msgpack:"manual_gear"`
	GearImmediate bool    `msgpack:"gear_immediate"`
}

// NewCarControls creates a new CarControls
func NewCarControls() *CarControls {
	return &CarControls{
		Throttle:      0,
		Steering:      0,
		Brake:         0,
		Handbrake:     false,
		IsManualGear:  false,
		ManualGear:    0,
		GearImmediate: false,
	}
}

// CarState represents car state
type CarState struct {
	Speed               float64          `msgpack:"speed"`
	Gear                int              `msgpack:"gear"`
	Rpm                 float64          `msgpack:"rpm"`
	MaxRpm              float64          `msgpack:"max_rpm"`
	Handbrake           bool             `msgpack:"handbrake"`
	Collision           *CollisionInfo   `msgpack:"collision"`
	KinematicsEstimated *KinematicsState `msgpack:"kinematics_estimated"`
	Timestamp           uint64           `msgpack:"timestamp"`
}

// NewCarState creates a new CarState
func NewCarState() *CarState {
	return &CarState{
		Speed:               0,
		Gear:                0,
		Rpm:                 0,
		MaxRpm:              0,
		Handbrake:           false,
		Collision:           NewCollisionInfo(),
		KinematicsEstimated: NewKinematicsState(),
		Timestamp:           0,
	}
}

// EnvironmentState represents environment state
type EnvironmentState struct {
	Position    *GeoPoint `msgpack:"position"`
	Gravity     *Vector3r `msgpack:"gravity"`
	AirPressure float64   `msgpack:"air_pressure"`
	Temperature float64   `msgpack:"temperature"`
	AirDensity  float64   `msgpack:"air_density"`
}

// GpsData represents GPS data
type GpsData struct {
	TimeStamp   uint64    `msgpack:"time_stamp"`
	GpsLocation *GeoPoint `msgpack:"gps_location"`
	Eph         float64   `msgpack:"eph"`
	Epv         float64   `msgpack:"epv"`
	Velocity    *Vector3r `msgpack:"velocity"`
	Fix         int       `msgpack:"fix"`
}

// NewGpsData creates a new GpsData
func NewGpsData() *GpsData {
	return &GpsData{
		TimeStamp:   0,
		GpsLocation: NewGeoPoint(0, 0, 0),
		Eph:         0,
		Epv:         0,
		Velocity:    NewVector3r(0, 0, 0),
		Fix:         0,
	}
}

// MeshPositionVertexBuffersResponse represents mesh position vertex buffers response
type MeshPositionVertexBuffersResponse struct {
	Name     string    `msgpack:"name"`
	Vertices []float32 `msgpack:"vertices"`
	Indices  []int32   `msgpack:"indices"`
}

// NewMeshPositionVertexBuffersResponse creates a new MeshPositionVertexBuffersResponse
func NewMeshPositionVertexBuffersResponse() *MeshPositionVertexBuffersResponse {
	return &MeshPositionVertexBuffersResponse{
		Name:     "",
		Vertices: make([]float32, 0),
		Indices:  make([]int32, 0),
	}
}

// DetectionInfo represents detection information
type DetectionInfo struct {
	Name     string    `msgpack:"name"`
	GeoPoint *GeoPoint `msgpack:"geo_point"`
	Box2D    *Box2D    `msgpack:"box2d"`
	Box3D    *Box3D    `msgpack:"box3d"`
}

// NewDetectionInfo creates a new DetectionInfo
func NewDetectionInfo() *DetectionInfo {
	return &DetectionInfo{
		Name:     "",
		GeoPoint: NewGeoPoint(0, 0, 0),
		Box2D:    NewBox2D(),
		Box3D:    NewBox3D(),
	}
}

// Box2D represents a 2D bounding box
type Box2D struct {
	Min *Vector2r `msgpack:"min"`
	Max *Vector2r `msgpack:"max"`
}

// NewBox2D creates a new Box2D
func NewBox2D() *Box2D {
	return &Box2D{
		Min: NewVector2r(0, 0),
		Max: NewVector2r(0, 0),
	}
}

// Box3D represents a 3D bounding box
type Box3D struct {
	Min *Vector3r `msgpack:"min"`
	Max *Vector3r `msgpack:"max"`
}

// NewBox3D creates a new Box3D
func NewBox3D() *Box3D {
	return &Box3D{
		Min: NewVector3r(0, 0, 0),
		Max: NewVector3r(0, 0, 0),
	}
}
