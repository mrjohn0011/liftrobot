package main

import (
	"encoding/json"
	"image"
	"math"
	"sync"

	"gocv.io/x/gocv"
)

const (
	MarkerSizeMm = 30.9
)

// Calibration data for robot camera
var (
	// Camera Matrix (mtx) - 3x3
	camMtx = []float64{
		290.39520024222685, 0.0, 154.16884335751925,
		0.0, 289.4113380167778, 131.39233225552147,
		0.0, 0.0, 1.0,
	}
	// Distortion Coefficients (dist) - 1x5
	distCoeffs = []float64{
		-0.03190362834056818, 0.26547577817938117, 0.002005118190611982,
		0.0007657609470104757, -0.6780840433341111,
	}
)

type Marker struct {
	Id       int          `json:"id"`
	Distance float64      `json:"distance_mm"`
	Dx       float64      `json:"offset_x_mm"`
	Angle    float64      `json:"yaw_deg"`
	Corners  [][2]float64 `json:"corners"`
}

type FrameMessage struct {
	Type    string
	Image   []byte
	Markers []Marker
}

func NewFrameMessage(image []byte, markers []Marker) FrameMessage {
	return FrameMessage{
		Type:    "aruco_data",
		Image:   image,
		Markers: markers,
	}
}

type frameMessageJSON struct {
	Type    string   `json:"type"`
	Markers []Marker `json:"markers"`
}

func (f FrameMessage) MarshalJSON() ([]byte, error) {
	return json.Marshal(frameMessageJSON{Type: f.Type, Markers: f.Markers})
}

type GlobalDetector struct {
	aruco     gocv.ArucoDetector
	clahe     gocv.CLAHE
	camMtx    gocv.Mat
	distCoeff gocv.Mat
	objPts    gocv.Point3fVector
}

var (
	detOnce sync.Once
	det     *GlobalDetector
)

func getGlobalDetector() *GlobalDetector {
	detOnce.Do(func() {
		d := &GlobalDetector{}
		
		params := gocv.NewArucoDetectorParameters()
		params.SetAdaptiveThreshWinSizeMin(3)
		params.SetAdaptiveThreshWinSizeMax(23)
		params.SetAdaptiveThreshWinSizeStep(4)
		params.SetAdaptiveThreshConstant(7)
		params.SetMinMarkerPerimeterRate(0.02)
		params.SetMaxMarkerPerimeterRate(4.0)
		params.SetPolygonalApproxAccuracyRate(0.05)
		params.SetMinCornerDistanceRate(0.01)
		params.SetErrorCorrectionRate(0.8)
		
		dictionary := gocv.GetPredefinedDictionary(gocv.ArucoDictArucoOriginal)
		d.aruco = gocv.NewArucoDetectorWithParams(dictionary, params)

		d.clahe = gocv.NewCLAHEWithParams(2.0, image.Point{X: 4, Y: 4})
		d.camMtx, d.distCoeff = getCvCalibrationMatrix()
		d.objPts = getObjectPoints()
		
		det = d
	})
	return det
}

func getCvCalibrationMatrix() (matrix gocv.Mat, distortion gocv.Mat) {
	mtx := gocv.NewMatWithSize(3, 3, gocv.MatTypeCV64F)
	for i, v := range camMtx {
		mtx.SetDoubleAt(i/3, i%3, v)
	}

	dist := gocv.NewMatWithSize(1, 5, gocv.MatTypeCV64F)
	for i, v := range distCoeffs {
		dist.SetDoubleAt(0, i, v)
	}
	return mtx, dist
}

func getObjectPoints() gocv.Point3fVector {
	half := float32(MarkerSizeMm / 2.0)
	objPoints := gocv.NewPoint3fVectorFromPoints([]gocv.Point3f{
		{X: -half, Y: half, Z: 0},  // TL
		{X: half, Y: half, Z: 0},   // TR
		{X: half, Y: -half, Z: 0},  // BR
		{X: -half, Y: -half, Z: 0}, // BL
	})
	
	return objPoints
}

func calculatePose(objPoints gocv.Point3fVector, imgPoints gocv.Point2fVector, mtx, dist gocv.Mat) (dx, distance, yaw float64, ok bool) {
	rvec := gocv.NewMat()
	defer rvec.Close()
	tvec := gocv.NewMat()
	defer tvec.Close()

	if !gocv.SolvePnP(objPoints, imgPoints, mtx, dist, &rvec, &tvec, false, 0) {
		return 0, 0, 0, false
	}

	tx := tvec.GetDoubleAt(0, 0)
	ty := tvec.GetDoubleAt(1, 0)
	tz := tvec.GetDoubleAt(2, 0)

	dx = tx
	distance = math.Sqrt(tx*tx + ty*ty + tz*tz)

	rmat := gocv.NewMat()
	defer rmat.Close()
	gocv.Rodrigues(rvec, &rmat)
	
	mx := rmat.GetDoubleAt(0, 0)
	mz := rmat.GetDoubleAt(2, 0)
	yaw = math.Atan2(mz, mx) * (180 / math.Pi)
	
	return dx, distance, yaw, true
}

func enhanceAndDetect(d *GlobalDetector, frame []byte) (corners [][]gocv.Point2f, ids []int, err error) {
	img, decErr := gocv.IMDecode(frame, gocv.IMReadGrayScale)
	if decErr != nil {
		return nil, nil, decErr
	}
	defer img.Close()

	enhanced := gocv.NewMat()
	defer enhanced.Close()
	d.clahe.Apply(img, &enhanced)

	detectedCorners, detectedIds, _ := d.aruco.DetectMarkers(enhanced)
	return detectedCorners, detectedIds, nil
}

func cornersToFloat64(pts []gocv.Point2f) [][2]float64 {
	result := make([][2]float64, len(pts))
	for i, p := range pts {
		result[i] = [2]float64{float64(p.X), float64(p.Y)}
	}
	return result
}

func markerFromCorners(id int, pts []gocv.Point2f, d *GlobalDetector) (Marker, bool) {
	imgPoints := gocv.NewPoint2fVectorFromPoints(pts)
	defer imgPoints.Close()

	dx, distance, yaw, ok := calculatePose(d.objPts, imgPoints, d.camMtx, d.distCoeff)
	if !ok {
		return Marker{}, false
	}
	return Marker{
		Id:       id,
		Distance: math.Round(distance),
		Dx:       math.Round(dx),
		Angle:    math.Round(yaw),
		Corners:  cornersToFloat64(pts),
	}, true
}

func DetectMarkers(frame []byte) []Marker {
	d := getGlobalDetector()

	corners, ids, err := enhanceAndDetect(d, frame)
	if err != nil {
		return nil
	}

	uniqueMarkers := make(map[int]Marker, len(ids))
	for i, id := range ids {
		if id < 1 || id > 10 {
			continue
		}
		if _, exists := uniqueMarkers[id]; exists {
			continue
		}
		if m, ok := markerFromCorners(id, corners[i], d); ok {
			uniqueMarkers[id] = m
		}
	}

	result := make([]Marker, 0, len(uniqueMarkers))
	for _, m := range uniqueMarkers {
		result = append(result, m)
	}
	return result
}