package airsim

import (
	"time"
)

// CarClient represents a client for controlling car vehicles
type CarClient struct {
	*VehicleClient
}

// NewCarClient creates a new car client
func NewCarClient(address string, timeout time.Duration) *CarClient {
	return &CarClient{
		VehicleClient: NewVehicleClient(address, timeout),
	}
}

// SetCarControls sets car controls
func (cc *CarClient) SetCarControls(controls *CarControls, vehicleName string) error {
	err := cc.call("setCarControls", nil, controls, vehicleName)
	return err
}

// GetCarState gets car state
func (cc *CarClient) GetCarState(vehicleName string) (*CarState, error) {
	var result *CarState
	err := cc.call("getCarState", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetCarControls gets car controls
func (cc *CarClient) GetCarControls(vehicleName string) (*CarControls, error) {
	var result *CarControls
	err := cc.call("getCarControls", &result, vehicleName)
	if err != nil {
		return nil, err
	}
	return result, nil
}
