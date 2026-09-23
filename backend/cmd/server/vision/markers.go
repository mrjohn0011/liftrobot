package vision

import (
	"encoding/json"
	"image"
	"math"
	"sync"

	"github.com/mrjohn0011/liftrobot/cmd/server/dlog"
	"gocv.io/x/gocv"
)

const MarkerSizeMm = 30.9

type Marker struct {
	Id       int          `json:"id"`
	Distance float64      `json:"distance_mm"`
	Dx       float64      `json:"offset_x_mm"`
	Dy       float64      `json:"offset_y_mm"`
	Angle    float64      `json:"yaw_deg"`
	Corners  [][2]float64 `json:"corners"`
}

// Frame bundles a raw JPEG image with the markers detected in it.
type Frame struct {
	Image   []byte
	Markers []Marker
}

type frameJSON struct {
	Type    string   `json:"type"`
	Markers []Marker `json:"markers"`
}

// MarshalJSON emits only the metadata (type + markers), not the raw image bytes.
func (f Frame) MarshalJSON() ([]byte, error) {
	return json.Marshal(frameJSON{Type: "aruco_data", Markers: f.Markers})
}

type detector struct {
	aruco     gocv.ArucoDetector
	clahe     gocv.CLAHE
	camMtx    gocv.Mat
	distCoeff gocv.Mat
	objPts    gocv.Point3fVector
}

var (
	detOnce sync.Once
	det     *detector
)

func getDetector() *detector {
	detOnce.Do(func() {
		d := &detector{}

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
		d.camMtx, d.distCoeff = buildCalibrationMatrix()
		d.objPts = buildObjectPoints()

		det = d
	})
	return det
}

func buildCalibrationMatrix() (gocv.Mat, gocv.Mat) {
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

func buildObjectPoints() gocv.Point3fVector {
	half := float32(MarkerSizeMm / 2.0)
	return gocv.NewPoint3fVectorFromPoints([]gocv.Point3f{
		{X: -half, Y: half, Z: 0},  // TL
		{X: half, Y: half, Z: 0},   // TR
		{X: half, Y: -half, Z: 0},  // BR
		{X: -half, Y: -half, Z: 0}, // BL
	})
}

func enhanceAndDetect(d *detector, frame []byte) ([][]gocv.Point2f, []int, error) {
	img, err := gocv.IMDecode(frame, gocv.IMReadGrayScale)
	if err != nil {
		return nil, nil, err
	}
	defer img.Close()

	enhanced := gocv.NewMat()
	defer enhanced.Close()
	d.clahe.Apply(img, &enhanced)

	corners, ids, _ := d.aruco.DetectMarkers(enhanced)
	dlog.Debugf("vision.DetectMarkers", "aruco detector returned %d candidate marker(s): ids=%v", len(ids), ids)
	return corners, ids, nil
}

func calculatePose(objPoints gocv.Point3fVector, imgPoints gocv.Point2fVector, mtx, dist gocv.Mat) (dx, dy, distance, yaw float64, ok bool) {
	rvec := gocv.NewMat()
	defer rvec.Close()
	tvec := gocv.NewMat()
	defer tvec.Close()

	if !gocv.SolvePnP(objPoints, imgPoints, mtx, dist, &rvec, &tvec, false, 0) {
		return 0, 0, 0, 0, false
	}

	tx := tvec.GetDoubleAt(0, 0)
	ty := tvec.GetDoubleAt(1, 0)
	tz := tvec.GetDoubleAt(2, 0)
	dx = tx
	dy = ty
	distance = math.Sqrt(tx*tx + ty*ty + tz*tz)

	rmat := gocv.NewMat()
	defer rmat.Close()
	gocv.Rodrigues(rvec, &rmat)
	yaw = math.Atan2(rmat.GetDoubleAt(2, 0), rmat.GetDoubleAt(0, 0)) * (180 / math.Pi)

	return dx, dy, distance, yaw, true
}

func markerFromCorners(id int, pts []gocv.Point2f, d *detector) (Marker, bool) {
	imgPoints := gocv.NewPoint2fVectorFromPoints(pts)
	defer imgPoints.Close()

	dx, dy, distance, yaw, ok := calculatePose(d.objPts, imgPoints, d.camMtx, d.distCoeff)
	if !ok {
		dlog.Debugf("vision.calculatePose", "marker %d: SolvePnP failed to converge on %d corner points, dropping", id, len(pts))
		return Marker{}, false
	}
	result := make([][2]float64, len(pts))
	for i, p := range pts {
		result[i] = [2]float64{float64(p.X), float64(p.Y)}
	}
	return Marker{
		Id:       id,
		Distance: math.Round(distance),
		Dx:       math.Round(dx),
		Dy:       math.Round(dy),
		Angle:    math.Round(yaw),
		Corners:  result,
	}, true
}

// DetectMarkers decodes a JPEG frame, runs ArUco detection, and returns all
// found markers with their 3D pose. IDs outside [1,10] are filtered out.
func DetectMarkers(frame []byte) []Marker {
	d := getDetector()
	corners, ids, err := enhanceAndDetect(d, frame)
	if err != nil {
		dlog.Debugf("vision.DetectMarkers", "frame decode/detect error: %v", err)
		return nil
	}

	uniqueMarkers := make(map[int]Marker, len(ids))
	for i, id := range ids {
		if id < 1 || id > 10 {
			dlog.Debugf("vision.DetectMarkers", "candidate id=%d out of range [1,10], filtered out", id)
			continue
		}
		if _, exists := uniqueMarkers[id]; exists {
			dlog.Debugf("vision.DetectMarkers", "candidate id=%d is a duplicate in this frame, keeping first occurrence", id)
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

	if len(result) == 0 {
		dlog.Debugf("vision.DetectMarkers", "no valid markers in this frame (%d raw candidates)", len(ids))
	} else {
		for _, m := range result {
			dlog.Debugf("vision.DetectMarkers", "marker %d: dx=%.0fmm dy=%.0fmm distance=%.0fmm angle=%.1f°",
				m.Id, m.Dx, m.Dy, m.Distance, m.Angle)
		}
	}
	return result
}
