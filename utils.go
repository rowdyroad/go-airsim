package airsim

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"reflect"
)

// ToEulerianAngles converts quaternion to Euler angles (pitch, roll, yaw)
// https://en.wikipedia.org/wiki/Conversion_between_quaternions_and_Euler_angles
func ToEulerianAngles(q *Quaternionr) (pitch, roll, yaw float64) {
	z := q.ZVal
	y := q.YVal
	x := q.XVal
	w := q.WVal
	ysqr := y * y

	// roll (x-axis rotation)
	t0 := +2.0 * (w*x + y*z)
	t1 := +1.0 - 2.0*(x*x+ysqr)
	roll = math.Atan2(t0, t1)

	// pitch (y-axis rotation)
	t2 := +2.0 * (w*y - z*x)
	if t2 > 1.0 {
		t2 = 1.0
	}
	if t2 < -1.0 {
		t2 = -1.0
	}
	pitch = math.Asin(t2)

	// yaw (z-axis rotation)
	t3 := +2.0 * (w*z + x*y)
	t4 := +1.0 - 2.0*(ysqr+z*z)
	yaw = math.Atan2(t3, t4)

	return pitch, roll, yaw
}

// ToQuaternion converts Euler angles to quaternion
func ToQuaternion(pitch, roll, yaw float64) *Quaternionr {
	t0 := math.Cos(yaw * 0.5)
	t1 := math.Sin(yaw * 0.5)
	t2 := math.Cos(roll * 0.5)
	t3 := math.Sin(roll * 0.5)
	t4 := math.Cos(pitch * 0.5)
	t5 := math.Sin(pitch * 0.5)

	q := NewQuaternionr(0, 0, 0, 0)
	q.WVal = t0*t2*t4 + t1*t3*t5 // w
	q.XVal = t0*t3*t4 - t1*t2*t5 // x
	q.YVal = t0*t2*t5 + t1*t3*t4 // y
	q.ZVal = t1*t2*t4 - t0*t3*t5 // z
	return q
}

// StringToUint8Array converts string to uint8 array
func StringToUint8Array(bstr []byte) []uint8 {
	return bstr
}

// StringToFloatArray converts string to float32 array
func StringToFloatArray(bstr []byte) []float32 {
	if len(bstr) == 0 {
		return make([]float32, 0)
	}

	// Assume data is stored as little-endian float32
	floats := make([]float32, len(bstr)/4)
	for i := 0; i < len(floats); i++ {
		offset := i * 4
		if offset+4 <= len(bstr) {
			bits := binary.LittleEndian.Uint32(bstr[offset : offset+4])
			floats[i] = math.Float32frombits(bits)
		}
	}
	return floats
}

// ListTo2DFloatArray converts list to 2D float32 array
func ListTo2DFloatArray(flst []float32, width, height int) [][]float32 {
	if len(flst) != width*height {
		return nil
	}

	result := make([][]float32, height)
	for i := 0; i < height; i++ {
		result[i] = make([]float32, width)
		for j := 0; j < width; j++ {
			result[i][j] = flst[i*width+j]
		}
	}
	return result
}

// GetPfmArray gets 2D array from ImageResponse
func GetPfmArray(response *ImageResponse) [][]float32 {
	return ListTo2DFloatArray(response.ImageDataFloat, int(response.Width), int(response.Height))
}

// GetPublicFields gets public fields of a struct
func GetPublicFields(obj interface{}) []string {
	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	var fields []string
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		// Skip private fields (starting with lowercase)
		if field.Name[0] >= 'A' && field.Name[0] <= 'Z' {
			fields = append(fields, field.Name)
		}
	}
	return fields
}

// ToDict converts struct to map
func ToDict(obj interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		if field.Name[0] >= 'A' && field.Name[0] <= 'Z' {
			result[field.Name] = v.Field(i).Interface()
		}
	}
	return result
}

// ToStr converts object to string
func ToStr(obj interface{}) string {
	dict := ToDict(obj)
	return fmt.Sprintf("%v", dict)
}

// WriteFile writes binary data to file
func WriteFile(filename string, data []byte) error {
	return os.WriteFile(filename, data, 0644)
}

// WritePngFile writes image to PNG file
func WritePngFile(filename string, img image.Image) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()
	return png.Encode(file, img)
}

// BytesToImage converts bytes to image
func BytesToImage(data []byte) (image.Image, error) {
	reader := bytes.NewReader(data)
	img, _, err := image.Decode(reader)
	return img, err
}

// FloatArrayToImage converts float32 array to image
func FloatArrayToImage(data []float32, width, height int) *image.Gray {
	if len(data) != width*height {
		return nil
	}

	img := image.NewGray(image.Rect(0, 0, width, height))

	// Find min and max for normalization
	min := float32(math.MaxFloat32)
	max := float32(-math.MaxFloat32)
	for _, val := range data {
		if val < min {
			min = val
		}
		if val > max {
			max = val
		}
	}

	// Normalize and convert to grayscale
	range_val := max - min
	if range_val == 0 {
		range_val = 1
	}

	for i, val := range data {
		normalized := (val - min) / range_val
		gray := uint8(normalized * 255)
		img.Pix[i] = gray
	}

	return img
}

// Uint8ArrayToImage converts uint8 array to image
func Uint8ArrayToImage(data []uint8, width, height int) *image.Gray {
	if len(data) != width*height {
		return nil
	}

	img := image.NewGray(image.Rect(0, 0, width, height))
	copy(img.Pix, data)
	return img
}

// WaitKey waits for key press (stub for Go)
func WaitKey(message string) {
	if message != "" {
		fmt.Print(message)
	}
	fmt.Print("Press Enter to continue...")
	_, _ = fmt.Scanln()
}

// GetDistanceBetweenPoints calculates distance between two points
func GetDistanceBetweenPoints(p1, p2 *Vector3r) float64 {
	dx := p1.XVal - p2.XVal
	dy := p1.YVal - p2.YVal
	dz := p1.ZVal - p2.ZVal
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

// GetDistanceBetweenPoints2D calculates 2D distance between two points
func GetDistanceBetweenPoints2D(p1, p2 *Vector2r) float64 {
	dx := p1.XVal - p2.XVal
	dy := p1.YVal - p2.YVal
	return math.Sqrt(dx*dx + dy*dy)
}

// GetYawFromQuaternion gets yaw angle from quaternion
func GetYawFromQuaternion(q *Quaternionr) float64 {
	_, _, yaw := ToEulerianAngles(q)
	return yaw
}

// GetPitchFromQuaternion gets pitch angle from quaternion
func GetPitchFromQuaternion(q *Quaternionr) float64 {
	pitch, _, _ := ToEulerianAngles(q)
	return pitch
}

// GetRollFromQuaternion gets roll angle from quaternion
func GetRollFromQuaternion(q *Quaternionr) float64 {
	_, roll, _ := ToEulerianAngles(q)
	return roll
}

// RadiansToDegrees converts radians to degrees
func RadiansToDegrees(radians float64) float64 {
	return radians * 180.0 / math.Pi
}

// DegreesToRadians converts degrees to radians
func DegreesToRadians(degrees float64) float64 {
	return degrees * math.Pi / 180.0
}

// Clamp constrains value to given range
func Clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// Lerp performs linear interpolation
func Lerp(a, b, t float64) float64 {
	return a + t*(b-a)
}

// IsNaN checks if value is NaN
func IsNaN(value float64) bool {
	return math.IsNaN(value)
}

// IsInf checks if value is infinity
func IsInf(value float64) bool {
	return math.IsInf(value, 0)
}

// FormatVector3r formats Vector3r to string
func FormatVector3r(v *Vector3r) string {
	return fmt.Sprintf("Vector3r(x_val=%f, y_val=%f, z_val=%f)", v.XVal, v.YVal, v.ZVal)
}

// FormatVector2r formats Vector2r to string
func FormatVector2r(v *Vector2r) string {
	return fmt.Sprintf("Vector2r(x_val=%f, y_val=%f)", v.XVal, v.YVal)
}

// FormatQuaternionr formats Quaternionr to string
func FormatQuaternionr(q *Quaternionr) string {
	return fmt.Sprintf("Quaternionr(w_val=%f, x_val=%f, y_val=%f, z_val=%f)",
		q.WVal, q.XVal, q.YVal, q.ZVal)
}

// FormatPose formats Pose to string
func FormatPose(p *Pose) string {
	return fmt.Sprintf("Pose(position=%s, orientation=%s)",
		FormatVector3r(p.Position), FormatQuaternionr(p.Orientation))
}
