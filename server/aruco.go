package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"image"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"gocv.io/x/gocv"
)

// Physical marker side length in mm.
// Empirically corrected: nominal 40mm but pose estimation read 259mm at 200mm distance.
// Corrected: 40 * (200/259) ≈ 30.9
const arucoMarkerLength = 30.9

// MarkerInfo is broadcast to stream clients.
type MarkerInfo struct {
	ID         int          `json:"id"`
	DistanceMM float64      `json:"distance_mm"`
	OffsetXMM  float64      `json:"offset_x_mm"`
	YawDeg     float64      `json:"yaw_deg"`
	Corners    [][2]float64 `json:"corners"`
}

// half-size marker points in marker coordinate system (Z=0 plane)
// Order: top-left, top-right, bottom-right, bottom-left
func markerObjectPoints() gocv.Point3fVector {
	h := float32(arucoMarkerLength / 2)
	pts := gocv.NewPoint3fVector()
	pts.Append(gocv.Point3f{X: -h, Y: h, Z: 0})
	pts.Append(gocv.Point3f{X: h, Y: h, Z: 0})
	pts.Append(gocv.Point3f{X: h, Y: -h, Z: 0})
	pts.Append(gocv.Point3f{X: -h, Y: -h, Z: 0})
	return pts
}

type detector struct {
	camMatrix gocv.Mat
	distCoeff gocv.Mat
	aruco     gocv.ArucoDetector
	clahe     gocv.CLAHE
	objPts    gocv.Point3fVector
}

var (
	detOnce sync.Once
	det     *detector
)

func getDetector() *detector {
	detOnce.Do(func() {
		d := &detector{}
		d.camMatrix = buildCameraMatrix()
		d.distCoeff = buildDistCoeffs()
		d.clahe = gocv.NewCLAHEWithParams(2.0, image.Point{X: 4, Y: 4})
		d.objPts = markerObjectPoints()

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
		dict := gocv.GetPredefinedDictionary(gocv.ArucoDictArucoOriginal)
		d.aruco = gocv.NewArucoDetectorWithParams(dict, params)

		det = d
		runtime.SetFinalizer(det, func(d *detector) {
			d.camMatrix.Close()
			d.distCoeff.Close()
			d.objPts.Close()
		})
	})
	return det
}

// buildCameraMatrix loads from calib.npz (if present) or falls back to approximation.
func buildCameraMatrix() gocv.Mat {
	cm, dc, ok := loadCalibNpz(calibPath())
	if ok {
		log.Printf("[aruco] Loaded calibration from %s", calibPath())
		_ = dc // stored separately
		return cm
	}
	log.Println("[aruco] calib.npz not found, using approximate camera matrix")
	m := gocv.NewMatWithSize(3, 3, gocv.MatTypeCV64F)
	focal := 0.8 * 320.0
	m.SetDoubleAt(0, 0, focal)
	m.SetDoubleAt(0, 2, 160.0)
	m.SetDoubleAt(1, 1, focal)
	m.SetDoubleAt(1, 2, 120.0)
	m.SetDoubleAt(2, 2, 1.0)
	return m
}

func buildDistCoeffs() gocv.Mat {
	_, dc, ok := loadCalibNpz(calibPath())
	if ok {
		return dc
	}
	return gocv.NewMatWithSize(1, 4, gocv.MatTypeCV64F)
}

func calibPath() string {
	if v := os.Getenv("CALIB_DIR"); v != "" {
		return filepath.Join(v, "calib.npz")
	}
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "calibration", "calib.npz")
}

// loadCalibNpz reads camera_matrix and dist_coeffs from a numpy .npz file.
// .npz is a zip of .npy files; each .npy has a 128-byte header then float64 data.
func loadCalibNpz(path string) (cm, dc gocv.Mat, ok bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return
	}

	arrays := map[string][]float64{}
	shapes := map[string][]int{}
	for _, f := range zr.File {
		name := strings.TrimSuffix(f.Name, ".npy")
		rc, err := f.Open()
		if err != nil {
			continue
		}
		arr, shape, err := readNpy(rc)
		rc.Close()
		if err == nil {
			arrays[name] = arr
			shapes[name] = shape
		}
	}

	cmArr, hasCM := arrays["camera_matrix"]
	dcArr, hasDC := arrays["dist_coeffs"]
	if !hasCM || !hasDC {
		return
	}

	cmShape := shapes["camera_matrix"]
	if len(cmShape) < 2 || cmShape[0] != 3 || cmShape[1] != 3 || len(cmArr) != 9 {
		return
	}
	cm = gocv.NewMatWithSize(3, 3, gocv.MatTypeCV64F)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			cm.SetDoubleAt(i, j, cmArr[i*3+j])
		}
	}

	dcShape := shapes["dist_coeffs"]
	n := 1
	for _, s := range dcShape {
		n *= s
	}
	if n == 0 || len(dcArr) < n {
		cm.Close()
		return
	}
	dc = gocv.NewMatWithSize(1, n, gocv.MatTypeCV64F)
	for i := 0; i < n; i++ {
		dc.SetDoubleAt(0, i, dcArr[i])
	}

	ok = true
	return
}

// readNpy parses a numpy .npy file (v1.0 or v2.0), returns float64 values and shape.
func readNpy(r interface{ Read([]byte) (int, error) }) (data []float64, shape []int, err error) {
	// Read magic + version (10 bytes)
	header := make([]byte, 10)
	if _, err = readFull(r, header); err != nil {
		return
	}
	// version 1.0: header_len at bytes 8-9 (little-endian uint16)
	// version 2.0: header_len at bytes 8-11 (little-endian uint32)
	var hdrLen int
	if header[6] == 1 {
		hdrLen = int(binary.LittleEndian.Uint16(header[8:10]))
	} else {
		extra := make([]byte, 2)
		if _, err = readFull(r, extra); err != nil {
			return
		}
		hdrLen = int(binary.LittleEndian.Uint32(append(header[8:10], extra...)))
	}

	hdrBuf := make([]byte, hdrLen)
	if _, err = readFull(r, hdrBuf); err != nil {
		return
	}
	hdrStr := string(hdrBuf)

	// Parse shape from header dict, e.g. 'shape': (3, 3,)
	shape = parseNpyShape(hdrStr)

	n := 1
	for _, s := range shape {
		n *= s
	}

	// Read float64 data (little-endian)
	buf := make([]byte, n*8)
	if _, err = readFull(r, buf); err != nil {
		return
	}
	data = make([]float64, n)
	for i := range data {
		bits := binary.LittleEndian.Uint64(buf[i*8 : i*8+8])
		data[i] = math.Float64frombits(bits)
	}
	return
}

func readFull(r interface{ Read([]byte) (int, error) }, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := r.Read(buf[total:])
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

// parseNpyShape extracts shape tuple from numpy header string.
func parseNpyShape(hdr string) []int {
	start := strings.Index(hdr, "'shape'")
	if start < 0 {
		start = strings.Index(hdr, "\"shape\"")
	}
	if start < 0 {
		return nil
	}
	open := strings.Index(hdr[start:], "(")
	close := strings.Index(hdr[start:], ")")
	if open < 0 || close < 0 {
		return nil
	}
	inner := hdr[start+open+1 : start+close]
	parts := strings.Split(inner, ",")
	shape := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if v, err := strconv.Atoi(p); err == nil {
			shape = append(shape, v)
		}
	}
	return shape
}

// DetectAruco detects ArUco markers in a JPEG frame.
func DetectAruco(jpegBytes []byte) []MarkerInfo {
	d := getDetector()

	gray, err := gocv.IMDecode(jpegBytes, gocv.IMReadGrayScale)
	if err != nil {
		return nil
	}
	defer gray.Close()
	if gray.Empty() {
		return nil
	}

	enhanced := gocv.NewMat()
	defer enhanced.Close()
	d.clahe.Apply(gray, &enhanced)

	corners, ids, _ := d.aruco.DetectMarkers(enhanced)
	if len(ids) == 0 {
		return nil
	}

	results := make([]MarkerInfo, 0, len(ids))
	for i, id := range ids {
		if id < 1 || id > 9 {
			continue
		}

		imgPts := gocv.NewPoint2fVectorFromPoints(corners[i])
		rvec := gocv.NewMat()
		tvec := gocv.NewMat()

		gocv.SolvePnP(d.objPts, imgPts, d.camMatrix, d.distCoeff, &rvec, &tvec, false, 0)

		tx := tvec.GetDoubleAt(0, 0)
		ty := tvec.GetDoubleAt(1, 0)
		tz := tvec.GetDoubleAt(2, 0)
		distMM := math.Sqrt(tx*tx + ty*ty + tz*tz)

		rotMat := gocv.NewMat()
		gocv.Rodrigues(rvec, &rotMat)

		// Use marker +X axis projected onto XZ plane for yaw
		// (avoids 180° flip from Z-axis pointing toward camera)
		mx := rotMat.GetDoubleAt(0, 0)
		mz := rotMat.GetDoubleAt(2, 0)
		yawDeg := math.Atan2(mz, mx) * 180.0 / math.Pi

		pts := make([][2]float64, len(corners[i]))
		for j, pt := range corners[i] {
			pts[j] = [2]float64{float64(pt.X), float64(pt.Y)}
		}

		results = append(results, MarkerInfo{
			ID:         int(id),
			DistanceMM: math.Round(distMM*10) / 10,
			OffsetXMM:  math.Round(tx*10) / 10,
			YawDeg:     math.Round(yawDeg*10) / 10,
			Corners:    pts,
		})

		imgPts.Close()
		rvec.Close()
		tvec.Close()
		rotMat.Close()
	}
	return results
}
