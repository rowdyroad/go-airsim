package airsim

import (
	"time"
)

// MultirotorClient represents a client for controlling multirotor vehicles
type MultirotorClient struct {
	*VehicleClient
}

// NewMultirotorClient creates a new multirotor client
func NewMultirotorClient(address string, timeout time.Duration) *MultirotorClient {
	return &MultirotorClient{
		VehicleClient: NewVehicleClient(address, timeout),
	}
}

// TakeoffAsync performs takeoff asynchronously
func (mc *MultirotorClient) TakeoffAsync(maxWaitSeconds float64, vehicleName string) error {
	err := mc.call("takeoffAsync", nil, maxWaitSeconds, vehicleName)
	return err
}

// LandAsync performs landing asynchronously
func (mc *MultirotorClient) LandAsync(maxWaitSeconds float64, vehicleName string) error {
	err := mc.call("landAsync", nil, maxWaitSeconds, vehicleName)
	return err
}

// GoHomeAsync returns home asynchronously
func (mc *MultirotorClient) GoHomeAsync(maxWaitSeconds float64, vehicleName string) error {
	err := mc.call("goHomeAsync", nil, maxWaitSeconds, vehicleName)
	return err
}

// Takeoff performs takeoff synchronously
func (mc *MultirotorClient) Takeoff(maxWaitSeconds float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("takeoff", &result, maxWaitSeconds, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// Land performs landing synchronously
func (mc *MultirotorClient) Land(maxWaitSeconds float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("land", &result, maxWaitSeconds, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// GoHome returns home synchronously
func (mc *MultirotorClient) GoHome(maxWaitSeconds float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("goHome", &result, maxWaitSeconds, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveToPositionAsync moves to position asynchronously
func (mc *MultirotorClient) MoveToPositionAsync(x, y, z float64, velocity float64, maxWaitSeconds float64, drivetrain DrivetrainType, yawMode *YawMode, lookahead float64, adaptiveLookahead float64, vehicleName string) error {
	err := mc.call("moveToPositionAsync", nil, x, y, z, velocity, maxWaitSeconds, drivetrain, yawMode, lookahead, adaptiveLookahead, vehicleName)
	return err
}

// MoveToPosition moves to position synchronously
func (mc *MultirotorClient) MoveToPosition(x, y, z float64, velocity float64, maxWaitSeconds float64, drivetrain DrivetrainType, yawMode *YawMode, lookahead float64, adaptiveLookahead float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveToPosition", &result, x, y, z, velocity, maxWaitSeconds, drivetrain, yawMode, lookahead, adaptiveLookahead, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByVelocityAsync moves with given velocity asynchronously
func (mc *MultirotorClient) MoveByVelocityAsync(vx, vy, vz float64, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) error {
	err := mc.call("moveByVelocityAsync", nil, vx, vy, vz, duration, drivetrain, yawMode, vehicleName)
	return err
}

// MoveByVelocity moves with given velocity synchronously
func (mc *MultirotorClient) MoveByVelocity(vx, vy, vz float64, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByVelocity", &result, vx, vy, vz, duration, drivetrain, yawMode, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByVelocityZAsync moves with given velocity and height asynchronously
func (mc *MultirotorClient) MoveByVelocityZAsync(vx, vy, z float64, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) error {
	err := mc.call("moveByVelocityZAsync", nil, vx, vy, z, duration, drivetrain, yawMode, vehicleName)
	return err
}

// MoveByVelocityZ moves with given velocity and height synchronously
func (mc *MultirotorClient) MoveByVelocityZ(vx, vy, z float64, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByVelocityZ", &result, vx, vy, z, duration, drivetrain, yawMode, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveOnPathAsync moves along path asynchronously
func (mc *MultirotorClient) MoveOnPathAsync(path []*Vector3r, velocity float64, maxWaitSeconds float64, drivetrain DrivetrainType, yawMode *YawMode, lookahead float64, adaptiveLookahead float64, vehicleName string) error {
	err := mc.call("moveOnPathAsync", nil, path, velocity, maxWaitSeconds, drivetrain, yawMode, lookahead, adaptiveLookahead, vehicleName)
	return err
}

// MoveOnPath moves along path synchronously
func (mc *MultirotorClient) MoveOnPath(path []*Vector3r, velocity float64, maxWaitSeconds float64, drivetrain DrivetrainType, yawMode *YawMode, lookahead float64, adaptiveLookahead float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveOnPath", &result, path, velocity, maxWaitSeconds, drivetrain, yawMode, lookahead, adaptiveLookahead, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// RotateToYawAsync rotates to given yaw angle asynchronously
func (mc *MultirotorClient) RotateToYawAsync(yaw float64, maxWaitSeconds float64, margin float64, vehicleName string) error {
	err := mc.call("rotateToYawAsync", nil, yaw, maxWaitSeconds, margin, vehicleName)
	return err
}

// RotateToYaw rotates to given yaw angle synchronously
func (mc *MultirotorClient) RotateToYaw(yaw float64, maxWaitSeconds float64, margin float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("rotateToYaw", &result, yaw, maxWaitSeconds, margin, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// RotateByYawRateAsync rotates with given yaw rate asynchronously
func (mc *MultirotorClient) RotateByYawRateAsync(yawRate float64, duration float64, vehicleName string) error {
	err := mc.call("rotateByYawRateAsync", nil, yawRate, duration, vehicleName)
	return err
}

// RotateByYawRate rotates with given yaw rate synchronously
func (mc *MultirotorClient) RotateByYawRate(yawRate float64, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("rotateByYawRate", &result, yawRate, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// HoverAsync hovers asynchronously
func (mc *MultirotorClient) HoverAsync(vehicleName string) error {
	err := mc.call("hoverAsync", nil, vehicleName)
	return err
}

// Hover hovers synchronously
func (mc *MultirotorClient) Hover(vehicleName string) (bool, error) {
	var result bool
	err := mc.call("hover", &result, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByAngleAsync moves by given angles asynchronously
func (mc *MultirotorClient) MoveByAngleAsync(pitch, roll, z float64, yaw float64, duration float64, vehicleName string) error {
	err := mc.call("moveByAngleAsync", nil, pitch, roll, z, yaw, duration, vehicleName)
	return err
}

// MoveByAngle moves by given angles synchronously
func (mc *MultirotorClient) MoveByAngle(pitch, roll, z float64, yaw float64, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByAngle", &result, pitch, roll, z, yaw, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByAngleThrottleAsync moves by given angles with throttle asynchronously
func (mc *MultirotorClient) MoveByAngleThrottleAsync(pitch, roll, throttle float64, yawRate float64, duration float64, vehicleName string) error {
	err := mc.call("moveByAngleThrottleAsync", nil, pitch, roll, throttle, yawRate, duration, vehicleName)
	return err
}

// MoveByAngleThrottle moves by given angles with throttle synchronously
func (mc *MultirotorClient) MoveByAngleThrottle(pitch, roll, throttle float64, yawRate float64, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByAngleThrottle", &result, pitch, roll, throttle, yawRate, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByMotorPWMsAsync moves with given motor PWMs asynchronously
func (mc *MultirotorClient) MoveByMotorPWMsAsync(frontRightPwm, rearLeftPwm, frontLeftPwm, rearRightPwm float64, duration float64, vehicleName string) error {
	err := mc.call("moveByMotorPWMsAsync", nil, frontRightPwm, rearLeftPwm, frontLeftPwm, rearRightPwm, duration, vehicleName)
	return err
}

// MoveByMotorPWMs moves with given motor PWMs synchronously
func (mc *MultirotorClient) MoveByMotorPWMs(frontRightPwm, rearLeftPwm, frontLeftPwm, rearRightPwm float64, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByMotorPWMs", &result, frontRightPwm, rearLeftPwm, frontLeftPwm, rearRightPwm, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByRollPitchYawThrottleAsync moves with given angles and throttle asynchronously
func (mc *MultirotorClient) MoveByRollPitchYawThrottleAsync(roll, pitch, yaw, throttle float64, duration float64, vehicleName string) error {
	err := mc.call("moveByRollPitchYawThrottleAsync", nil, roll, pitch, yaw, throttle, duration, vehicleName)
	return err
}

// MoveByRollPitchYawThrottle moves with given angles and throttle synchronously
func (mc *MultirotorClient) MoveByRollPitchYawThrottle(roll, pitch, yaw, throttle float64, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByRollPitchYawThrottle", &result, roll, pitch, yaw, throttle, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByRollPitchYawrateThrottleAsync moves with given angles, yaw rate and throttle asynchronously
func (mc *MultirotorClient) MoveByRollPitchYawrateThrottleAsync(roll, pitch, yawRate, throttle float64, duration float64, vehicleName string) error {
	err := mc.call("moveByRollPitchYawrateThrottleAsync", nil, roll, pitch, yawRate, throttle, duration, vehicleName)
	return err
}

// MoveByRollPitchYawrateThrottle moves with given angles, yaw rate and throttle synchronously
func (mc *MultirotorClient) MoveByRollPitchYawrateThrottle(roll, pitch, yawRate, throttle float64, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByRollPitchYawrateThrottle", &result, roll, pitch, yawRate, throttle, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByRollPitchYawrateZAsync moves with given angles, yaw rate and height asynchronously
func (mc *MultirotorClient) MoveByRollPitchYawrateZAsync(roll, pitch, yawRate, z float64, duration float64, vehicleName string) error {
	err := mc.call("moveByRollPitchYawrateZAsync", nil, roll, pitch, yawRate, z, duration, vehicleName)
	return err
}

// MoveByRollPitchYawrateZ moves with given angles, yaw rate and height synchronously
func (mc *MultirotorClient) MoveByRollPitchYawrateZ(roll, pitch, yawRate, z float64, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByRollPitchYawrateZ", &result, roll, pitch, yawRate, z, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByAngleRatesAsync moves with given angle rates asynchronously
func (mc *MultirotorClient) MoveByAngleRatesAsync(pitchRate, rollRate, yawRate, z float64, duration float64, vehicleName string) error {
	err := mc.call("moveByAngleRatesAsync", nil, pitchRate, rollRate, yawRate, z, duration, vehicleName)
	return err
}

// MoveByAngleRates moves with given angle rates synchronously
func (mc *MultirotorClient) MoveByAngleRates(pitchRate, rollRate, yawRate, z float64, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByAngleRates", &result, pitchRate, rollRate, yawRate, z, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByAngleRatesZAsync moves with given angle rates and height asynchronously
func (mc *MultirotorClient) MoveByAngleRatesZAsync(pitchRate, rollRate, yawRate, z float64, duration float64, vehicleName string) error {
	err := mc.call("moveByAngleRatesZAsync", nil, pitchRate, rollRate, yawRate, z, duration, vehicleName)
	return err
}

// MoveByAngleRatesZ moves with given angle rates and height synchronously
func (mc *MultirotorClient) MoveByAngleRatesZ(pitchRate, rollRate, yawRate, z float64, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByAngleRatesZ", &result, pitchRate, rollRate, yawRate, z, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// SetAngleRateControllerGains sets angle rate controller gains
func (mc *MultirotorClient) SetAngleRateControllerGains(angleRateGains *PidGains, vehicleName string) error {
	err := mc.call("setAngleRateControllerGains", nil, angleRateGains, vehicleName)
	return err
}

// SetAngleLevelControllerGains sets angle level controller gains
func (mc *MultirotorClient) SetAngleLevelControllerGains(angleLevelGains *PidGains, vehicleName string) error {
	err := mc.call("setAngleLevelControllerGains", nil, angleLevelGains, vehicleName)
	return err
}

// SetVelocityControllerGains sets velocity controller gains
func (mc *MultirotorClient) SetVelocityControllerGains(velocityGains *PidGains, vehicleName string) error {
	err := mc.call("setVelocityControllerGains", nil, velocityGains, vehicleName)
	return err
}

// SetPositionControllerGains sets position controller gains
func (mc *MultirotorClient) SetPositionControllerGains(positionGains *PidGains, vehicleName string) error {
	err := mc.call("setPositionControllerGains", nil, positionGains, vehicleName)
	return err
}

// SetVisDistortion sets visibility distortion
func (mc *MultirotorClient) SetVisDistortion(enabled bool, vehicleName string) error {
	err := mc.call("setVisDistortion", nil, enabled, vehicleName)
	return err
}

// SetVisDistortionWeight sets visibility distortion weight
func (mc *MultirotorClient) SetVisDistortionWeight(visDistortionWeight float64, vehicleName string) error {
	err := mc.call("setVisDistortionWeight", nil, visDistortionWeight, vehicleName)
	return err
}

// SetWind sets wind
func (mc *MultirotorClient) SetWind(wind *Vector3r, vehicleName string) error {
	err := mc.call("setWind", nil, wind, vehicleName)
	return err
}

// SetWindWithGust sets wind with gusts
func (mc *MultirotorClient) SetWindWithGust(wind *Vector3r, gust *Vector3r, vehicleName string) error {
	err := mc.call("setWindWithGust", nil, wind, gust, vehicleName)
	return err
}

// GetGpsLocation gets GPS location
func (mc *MultirotorClient) GetGpsLocation(vehicleName string) (*GeoPoint, error) {
	var result *GeoPoint
	err := mc.call("getGpsLocation", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetRCData gets RC data
func (mc *MultirotorClient) GetRCData(vehicleName string) (*RCData, error) {
	var result *RCData
	err := mc.call("getRCData", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetPosition gets position
func (mc *MultirotorClient) GetPosition(vehicleName string) (*Vector3r, error) {
	var result *Vector3r
	err := mc.call("getPosition", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetVelocity gets velocity
func (mc *MultirotorClient) GetVelocity(vehicleName string) (*Vector3r, error) {
	var result *Vector3r
	err := mc.call("getVelocity", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetOrientation gets orientation
func (mc *MultirotorClient) GetOrientation(vehicleName string) (*Quaternionr, error) {
	var result *Quaternionr
	err := mc.call("getOrientation", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetPitchRollYaw gets pitch, roll and yaw angles
func (mc *MultirotorClient) GetPitchRollYaw(vehicleName string) (*Vector3r, error) {
	var result *Vector3r
	err := mc.call("getPitchRollYaw", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetRotorStates gets rotor states
func (mc *MultirotorClient) GetRotorStates(vehicleName string) ([]*RotorState, error) {
	var result []*RotorState
	err := mc.call("getRotorStates", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetRotorStatesAsString gets rotor states as string
func (mc *MultirotorClient) GetRotorStatesAsString(vehicleName string) (string, error) {
	var result string
	err := mc.call("getRotorStatesAsString", &result, vehicleName)
	if err != nil {
		return "", err
	}
	return result, nil
}

// WaitOnLastTask waits for the last task to complete
func (mc *MultirotorClient) WaitOnLastTask(maxWaitSeconds float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("waitOnLastTask", &result, maxWaitSeconds, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByManualAsync moves manually asynchronously
func (mc *MultirotorClient) MoveByManualAsync(vxMax, vyMax, zMin, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) error {
	err := mc.call("moveByManualAsync", nil, vxMax, vyMax, zMin, duration, drivetrain, yawMode, vehicleName)
	return err
}

// MoveByManual moves manually synchronously
func (mc *MultirotorClient) MoveByManual(vxMax, vyMax, zMin, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByManual", &result, vxMax, vyMax, zMin, duration, drivetrain, yawMode, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// SetSafety sets safety
func (mc *MultirotorClient) SetSafety(safetyEnable bool, vehicleName string) error {
	err := mc.call("setSafety", nil, safetyEnable, vehicleName)
	return err
}

// SetSafetyAllowedVolumes sets allowed safety volumes
func (mc *MultirotorClient) SetSafetyAllowedVolumes(volumes []*SafetyEval, vehicleName string) error {
	err := mc.call("setSafetyAllowedVolumes", nil, volumes, vehicleName)
	return err
}

// SetSafetyExclusionVolumes sets exclusion safety volumes
func (mc *MultirotorClient) SetSafetyExclusionVolumes(volumes []*SafetyEval, vehicleName string) error {
	err := mc.call("setSafetyExclusionVolumes", nil, volumes, vehicleName)
	return err
}

// SetSafetyFenceHeight sets safety fence height
func (mc *MultirotorClient) SetSafetyFenceHeight(fenceHeight float64, vehicleName string) error {
	err := mc.call("setSafetyFenceHeight", nil, fenceHeight, vehicleName)
	return err
}

// SetSafetyGeofence sets safety geofence
func (mc *MultirotorClient) SetSafetyGeofence(geofence []*GeoPoint, vehicleName string) error {
	err := mc.call("setSafetyGeofence", nil, geofence, vehicleName)
	return err
}

// SetSafetyRss sets safety RSS
func (mc *MultirotorClient) SetSafetyRss(rss float64, vehicleName string) error {
	err := mc.call("setSafetyRss", nil, rss, vehicleName)
	return err
}

// SetSafetyVolumes sets safety volumes
func (mc *MultirotorClient) SetSafetyVolumes(volumes []*SafetyEval, vehicleName string) error {
	err := mc.call("setSafetyVolumes", nil, volumes, vehicleName)
	return err
}

// SetSimulationMode sets simulation mode
func (mc *MultirotorClient) SetSimulationMode(isSimulationMode bool, vehicleName string) error {
	err := mc.call("setSimulationMode", nil, isSimulationMode, vehicleName)
	return err
}

// MoveByVelocityBodyFrameAsync moves with given velocity in body frame asynchronously
func (mc *MultirotorClient) MoveByVelocityBodyFrameAsync(vx, vy, vz, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) error {
	err := mc.call("moveByVelocityBodyFrameAsync", nil, vx, vy, vz, duration, drivetrain, yawMode, vehicleName)
	return err
}

// MoveByVelocityBodyFrame moves with given velocity in body frame synchronously
func (mc *MultirotorClient) MoveByVelocityBodyFrame(vx, vy, vz, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByVelocityBodyFrame", &result, vx, vy, vz, duration, drivetrain, yawMode, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByVelocityZBodyFrameAsync moves with given velocity and height in body frame asynchronously
func (mc *MultirotorClient) MoveByVelocityZBodyFrameAsync(vx, vy, z, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) error {
	err := mc.call("moveByVelocityZBodyFrameAsync", nil, vx, vy, z, duration, drivetrain, yawMode, vehicleName)
	return err
}

// MoveByVelocityZBodyFrame moves with given velocity and height in body frame synchronously
func (mc *MultirotorClient) MoveByVelocityZBodyFrame(vx, vy, z, duration float64, drivetrain DrivetrainType, yawMode *YawMode, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByVelocityZBodyFrame", &result, vx, vy, z, duration, drivetrain, yawMode, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveToGPSAsync moves to GPS location asynchronously
func (mc *MultirotorClient) MoveToGPSAsync(latitude, longitude, altitude, velocity float64, maxWaitSeconds float64, drivetrain DrivetrainType, yawMode *YawMode, lookahead float64, adaptiveLookahead float64, vehicleName string) error {
	err := mc.call("moveToGPSAsync", nil, latitude, longitude, altitude, velocity, maxWaitSeconds, drivetrain, yawMode, lookahead, adaptiveLookahead, vehicleName)
	return err
}

// MoveToGPS moves to GPS location synchronously
func (mc *MultirotorClient) MoveToGPS(latitude, longitude, altitude, velocity float64, maxWaitSeconds float64, drivetrain DrivetrainType, yawMode *YawMode, lookahead float64, adaptiveLookahead float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveToGPS", &result, latitude, longitude, altitude, velocity, maxWaitSeconds, drivetrain, yawMode, lookahead, adaptiveLookahead, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveToZAsync moves to given Z position asynchronously
func (mc *MultirotorClient) MoveToZAsync(z, velocity float64, maxWaitSeconds float64, yawMode *YawMode, lookahead float64, adaptiveLookahead float64, vehicleName string) error {
	err := mc.call("moveToZAsync", nil, z, velocity, maxWaitSeconds, yawMode, lookahead, adaptiveLookahead, vehicleName)
	return err
}

// MoveToZ moves to given Z position synchronously
func (mc *MultirotorClient) MoveToZ(z, velocity float64, maxWaitSeconds float64, yawMode *YawMode, lookahead float64, adaptiveLookahead float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveToZ", &result, z, velocity, maxWaitSeconds, yawMode, lookahead, adaptiveLookahead, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByRollPitchYawZAsync moves with given roll, pitch, yaw angles and Z position asynchronously
func (mc *MultirotorClient) MoveByRollPitchYawZAsync(roll, pitch, yaw, z, duration float64, vehicleName string) error {
	err := mc.call("moveByRollPitchYawZAsync", nil, roll, pitch, yaw, z, duration, vehicleName)
	return err
}

// MoveByRollPitchYawZ moves with given roll, pitch, yaw angles and Z position synchronously
func (mc *MultirotorClient) MoveByRollPitchYawZ(roll, pitch, yaw, z, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByRollPitchYawZ", &result, roll, pitch, yaw, z, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByAngleRatesThrottleAsync moves with given angle rates and throttle asynchronously
func (mc *MultirotorClient) MoveByAngleRatesThrottleAsync(rollRate, pitchRate, yawRate, throttle, duration float64, vehicleName string) error {
	err := mc.call("moveByAngleRatesThrottleAsync", nil, rollRate, pitchRate, yawRate, throttle, duration, vehicleName)
	return err
}

// MoveByAngleRatesThrottle moves with given angle rates and throttle synchronously
func (mc *MultirotorClient) MoveByAngleRatesThrottle(rollRate, pitchRate, yawRate, throttle, duration float64, vehicleName string) (bool, error) {
	var result bool
	err := mc.call("moveByAngleRatesThrottle", &result, rollRate, pitchRate, yawRate, throttle, duration, vehicleName)
	if err != nil {
		return false, err
	}
	return result, nil
}

// MoveByRC moves by RC control
func (mc *MultirotorClient) MoveByRC(rcData *RCData, vehicleName string) error {
	err := mc.call("moveByRC", nil, rcData, vehicleName)
	return err
}

// GetMultirotorState gets the current state of the multirotor
func (mc *MultirotorClient) GetMultirotorState(vehicleName string) (*MultirotorState, error) {
	var result *MultirotorState
	err := mc.call("getMultirotorState", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}
