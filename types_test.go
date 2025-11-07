package airsim

import (
	"math"
	"testing"
)

func TestVector3r(t *testing.T) {
	// Test Vector3r creation
	v := NewVector3r(1.0, 2.0, 3.0)
	if v.XVal != 1.0 || v.YVal != 2.0 || v.ZVal != 3.0 {
		t.Errorf("Vector3r creation error: expected (1,2,3), got (%f,%f,%f)", v.XVal, v.YVal, v.ZVal)
	}

	// Test NanVector3r
	nanV := NanVector3r()
	if !math.IsNaN(nanV.XVal) || !math.IsNaN(nanV.YVal) || !math.IsNaN(nanV.ZVal) {
		t.Error("NanVector3r creation error: values should be NaN")
	}
}

func TestVector2r(t *testing.T) {
	// Test Vector2r creation
	v := NewVector2r(1.0, 2.0)
	if v.XVal != 1.0 || v.YVal != 2.0 {
		t.Errorf("Vector2r creation error: expected (1,2), got (%f,%f)", v.XVal, v.YVal)
	}
}

func TestQuaternionr(t *testing.T) {
	// Test Quaternionr creation
	q := NewQuaternionr(1.0, 0.0, 0.0, 0.0)
	if q.WVal != 1.0 || q.XVal != 0.0 || q.YVal != 0.0 || q.ZVal != 0.0 {
		t.Errorf("Quaternionr creation error: expected (1,0,0,0), got (%f,%f,%f,%f)", q.WVal, q.XVal, q.YVal, q.ZVal)
	}
}

func TestPose(t *testing.T) {
	// Test Pose creation
	position := NewVector3r(1.0, 2.0, 3.0)
	orientation := NewQuaternionr(1.0, 0.0, 0.0, 0.0)
	pose := NewPose(position, orientation)

	if pose.Position != position {
		t.Error("Pose creation error: position does not match")
	}
	if pose.Orientation != orientation {
		t.Error("Pose creation error: orientation does not match")
	}
}

func TestToEulerianAngles(t *testing.T) {
	// Test quaternion to Euler angles conversion
	q := NewQuaternionr(1.0, 0.0, 0.0, 0.0) // unit quaternion
	pitch, roll, yaw := ToEulerianAngles(q)

	// For unit quaternion all angles should be close to zero
	tolerance := 1e-10
	if math.Abs(pitch) > tolerance || math.Abs(roll) > tolerance || math.Abs(yaw) > tolerance {
		t.Errorf("Euler angles conversion error: expected (0,0,0), got (%f,%f,%f)", pitch, roll, yaw)
	}
}

func TestToQuaternion(t *testing.T) {
	// Test Euler angles to quaternion conversion
	pitch, roll, yaw := 0.0, 0.0, 0.0
	q := ToQuaternion(pitch, roll, yaw)

	// For zero angles quaternion should be close to unit
	tolerance := 1e-10
	if math.Abs(q.WVal-1.0) > tolerance || math.Abs(q.XVal) > tolerance || math.Abs(q.YVal) > tolerance || math.Abs(q.ZVal) > tolerance {
		t.Errorf("Quaternion conversion error: expected (1,0,0,0), got (%f,%f,%f,%f)", q.WVal, q.XVal, q.YVal, q.ZVal)
	}
}

func TestGetDistanceBetweenPoints(t *testing.T) {
	// Test distance calculation between points
	p1 := NewVector3r(0.0, 0.0, 0.0)
	p2 := NewVector3r(3.0, 4.0, 0.0)
	distance := GetDistanceBetweenPoints(p1, p2)

	expected := 5.0 // distance from (0,0,0) to (3,4,0) = 5
	if math.Abs(distance-expected) > 1e-10 {
		t.Errorf("Distance calculation error: expected %f, got %f", expected, distance)
	}
}

func TestGetDistanceBetweenPoints2D(t *testing.T) {
	// Test 2D distance calculation between points
	p1 := NewVector2r(0.0, 0.0)
	p2 := NewVector2r(3.0, 4.0)
	distance := GetDistanceBetweenPoints2D(p1, p2)

	expected := 5.0 // distance from (0,0) to (3,4) = 5
	if math.Abs(distance-expected) > 1e-10 {
		t.Errorf("2D distance calculation error: expected %f, got %f", expected, distance)
	}
}

func TestRadiansToDegrees(t *testing.T) {
	// Test radians to degrees conversion
	radians := math.Pi / 2.0
	degrees := RadiansToDegrees(radians)
	expected := 90.0

	if math.Abs(degrees-expected) > 1e-10 {
		t.Errorf("Radians to degrees conversion error: expected %f, got %f", expected, degrees)
	}
}

func TestDegreesToRadians(t *testing.T) {
	// Test degrees to radians conversion
	degrees := 90.0
	radians := DegreesToRadians(degrees)
	expected := math.Pi / 2.0

	if math.Abs(radians-expected) > 1e-10 {
		t.Errorf("Degrees to radians conversion error: expected %f, got %f", expected, radians)
	}
}

func TestClamp(t *testing.T) {
	// Test Clamp function
	tests := []struct {
		value, min, max, expected float64
	}{
		{5.0, 0.0, 10.0, 5.0},   // value in range
		{-5.0, 0.0, 10.0, 0.0},  // value less than minimum
		{15.0, 0.0, 10.0, 10.0}, // value greater than maximum
		{0.0, 0.0, 10.0, 0.0},   // value equals minimum
		{10.0, 0.0, 10.0, 10.0}, // value equals maximum
	}

	for _, test := range tests {
		result := Clamp(test.value, test.min, test.max)
		if math.Abs(result-test.expected) > 1e-10 {
			t.Errorf("Clamp(%f, %f, %f) error: expected %f, got %f",
				test.value, test.min, test.max, test.expected, result)
		}
	}
}

func TestLerp(t *testing.T) {
	// Test Lerp function
	tests := []struct {
		a, b, t, expected float64
	}{
		{0.0, 10.0, 0.0, 0.0},  // t = 0
		{0.0, 10.0, 1.0, 10.0}, // t = 1
		{0.0, 10.0, 0.5, 5.0},  // t = 0.5
		{5.0, 15.0, 0.5, 10.0}, // t = 0.5
	}

	for _, test := range tests {
		result := Lerp(test.a, test.b, test.t)
		if math.Abs(result-test.expected) > 1e-10 {
			t.Errorf("Lerp(%f, %f, %f) error: expected %f, got %f",
				test.a, test.b, test.t, test.expected, result)
		}
	}
}

func TestIsNaN(t *testing.T) {
	// Test IsNaN function
	if !IsNaN(math.NaN()) {
		t.Error("IsNaN error: NaN should return true")
	}
	if IsNaN(1.0) {
		t.Error("IsNaN error: regular number should return false")
	}
}

func TestIsInf(t *testing.T) {
	// Test IsInf function
	if !IsInf(math.Inf(1)) {
		t.Error("IsInf error: positive infinity should return true")
	}
	if !IsInf(math.Inf(-1)) {
		t.Error("IsInf error: negative infinity should return true")
	}
	if IsInf(1.0) {
		t.Error("IsInf error: regular number should return false")
	}
}

func TestFormatVector3r(t *testing.T) {
	// Test Vector3r formatting
	v := NewVector3r(1.0, 2.0, 3.0)
	formatted := FormatVector3r(v)
	expected := "Vector3r(x_val=1.000000, y_val=2.000000, z_val=3.000000)"

	if formatted != expected {
		t.Errorf("Vector3r formatting error: expected '%s', got '%s'", expected, formatted)
	}
}

func TestFormatVector2r(t *testing.T) {
	// Test Vector2r formatting
	v := NewVector2r(1.0, 2.0)
	formatted := FormatVector2r(v)
	expected := "Vector2r(x_val=1.000000, y_val=2.000000)"

	if formatted != expected {
		t.Errorf("Vector2r formatting error: expected '%s', got '%s'", expected, formatted)
	}
}

func TestFormatQuaternionr(t *testing.T) {
	// Test Quaternionr formatting
	q := NewQuaternionr(1.0, 0.0, 0.0, 0.0)
	formatted := FormatQuaternionr(q)
	expected := "Quaternionr(w_val=1.000000, x_val=0.000000, y_val=0.000000, z_val=0.000000)"

	if formatted != expected {
		t.Errorf("Quaternionr formatting error: expected '%s', got '%s'", expected, formatted)
	}
}

func TestFormatPose(t *testing.T) {
	// Test Pose formatting
	position := NewVector3r(1.0, 2.0, 3.0)
	orientation := NewQuaternionr(1.0, 0.0, 0.0, 0.0)
	pose := NewPose(position, orientation)
	formatted := FormatPose(pose)

	// Check that string contains expected parts
	if len(formatted) == 0 {
		t.Error("Pose formatting error: string should not be empty")
	}
}

func TestStringToFloatArray(t *testing.T) {
	// Test string to float32 array conversion
	data := []byte{0x00, 0x00, 0x80, 0x3F, 0x00, 0x00, 0x00, 0x40} // 1.0, 2.0 in little-endian
	result := StringToFloatArray(data)

	if len(result) != 2 {
		t.Errorf("StringToFloatArray error: expected 2 elements, got %d", len(result))
	}

	// Check values (considering float32 precision)
	if math.Abs(float64(result[0])-1.0) > 1e-6 {
		t.Errorf("StringToFloatArray error: first element should be 1.0, got %f", result[0])
	}
	if math.Abs(float64(result[1])-2.0) > 1e-6 {
		t.Errorf("StringToFloatArray error: second element should be 2.0, got %f", result[1])
	}
}

func TestListTo2DFloatArray(t *testing.T) {
	// Test list to 2D array conversion
	data := []float32{1.0, 2.0, 3.0, 4.0}
	result := ListTo2DFloatArray(data, 2, 2)

	if result == nil {
		t.Error("ListTo2DFloatArray error: result should not be nil")
	}

	if len(result) != 2 || len(result[0]) != 2 {
		t.Errorf("ListTo2DFloatArray error: expected 2x2 array, got %dx%d", len(result), len(result[0]))
	}

	// Check values
	if result[0][0] != 1.0 || result[0][1] != 2.0 || result[1][0] != 3.0 || result[1][1] != 4.0 {
		t.Error("ListTo2DFloatArray error: incorrect values in array")
	}
}

func TestListTo2DFloatArrayInvalidSize(t *testing.T) {
	// Test with invalid size
	data := []float32{1.0, 2.0, 3.0}
	result := ListTo2DFloatArray(data, 2, 2) // should be 4 elements for 2x2

	if result != nil {
		t.Error("ListTo2DFloatArray error: should return nil for invalid size")
	}
}
