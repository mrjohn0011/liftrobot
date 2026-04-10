import math
from pathlib import Path

import cv2
import numpy as np

# Physical marker side length in mm.
# Empirically corrected: marker measured 40mm but pose estimation read 259mm at 200mm distance.
# Corrected value: 40 * (200 / 259) ≈ 30.9
ARUCO_MARKER_LENGTH = 30.9

# Load calibration from calib.npz if available, otherwise use approximation.
_CALIB_PATH = Path(__file__).parent / "calibration/calib.npz"

if _CALIB_PATH.exists():
    _calib = np.load(_CALIB_PATH)
    # Use calibration matrix as-is: calibration was done on original 320×240 frames.
    # We scale detected corners back to original coords before pose estimation,
    # so the matrix must match the original resolution — no scaling needed.
    CAMERA_MATRIX = _calib["camera_matrix"].astype(np.float64)
    DIST_COEFFS = _calib["dist_coeffs"].astype(np.float64)
    print(f"[aruco] Loaded calibration from {_CALIB_PATH}")
else:
    # Approximate intrinsic matrix for ESP32-CAM at 320×240
    # fx ≈ fy ≈ 0.8 * image_width for a typical wide-angle lens (~67° FOV)
    _CAM_W, _CAM_H = 320, 240
    _FOCAL = 0.8 * _CAM_W  # ~256 px
    CAMERA_MATRIX = np.array([
        [_FOCAL,      0, _CAM_W / 2],
        [     0, _FOCAL, _CAM_H / 2],
        [     0,      0,           1],
    ], dtype=np.float64)
    DIST_COEFFS = np.zeros((4, 1), dtype=np.float64)
    print("[aruco] calib.npz not found, using approximate camera matrix")


def _make_params() -> cv2.aruco.DetectorParameters:
    p = cv2.aruco.DetectorParameters()
    # Tune for small markers at low resolution with JPEG compression
    p.adaptiveThreshWinSizeMin = 3
    p.adaptiveThreshWinSizeMax = 23
    p.adaptiveThreshWinSizeStep = 4
    p.adaptiveThreshConstant = 7
    p.minMarkerPerimeterRate = 0.02   # allow markers ~6px side at 320px wide
    p.maxMarkerPerimeterRate = 4.0
    p.polygonalApproxAccuracyRate = 0.05
    p.minCornerDistanceRate = 0.01
    p.errorCorrectionRate = 0.8       # more tolerant of bit errors from JPEG
    return p


_detector = cv2.aruco.ArucoDetector(
    cv2.aruco.getPredefinedDictionary(cv2.aruco.DICT_ARUCO_ORIGINAL),
    _make_params(),
)


def _preprocess(gray: np.ndarray) -> np.ndarray:
    """CLAHE contrast enhancement for low-light / JPEG-compressed frames."""
    clahe = cv2.createCLAHE(clipLimit=2.0, tileGridSize=(4, 4))
    return clahe.apply(gray)


def detect(jpeg_bytes: bytes) -> list[dict]:
    """
    Detect ArUco markers in a JPEG frame.
    Returns a list of dicts with: id, distance_m, yaw_deg, corners.
    """
    arr = np.frombuffer(jpeg_bytes, dtype=np.uint8)
    frame = cv2.imdecode(arr, cv2.IMREAD_GRAYSCALE)
    if frame is None:
        return []

    frame = _preprocess(frame)

    corners, ids, _ = _detector.detectMarkers(frame)
    if ids is None:
        return []

    results = []
    rvecs, tvecs, _ = cv2.aruco.estimatePoseSingleMarkers(
        corners, ARUCO_MARKER_LENGTH, CAMERA_MATRIX, DIST_COEFFS
    )
    for i, marker_id in enumerate(ids.flatten()):
        # only markers 1-9 are allowed
        if not (1 <= marker_id <= 9):
            continue
        
        tvec = tvecs[i][0]
        rvec = rvecs[i][0]

        distance_mm = float(np.linalg.norm(tvec))

        # ArUco marker coordinate system: Z-axis points OUT from the marker face,
        # so when the marker faces the camera directly, its Z points toward the camera
        # (i.e., along -Z_camera). This means rot_mat[2,2] ≈ -1 at 0° yaw,
        # causing atan2-based formulas to return 180°.
        #
        # Fix: use the marker's +X axis (first column of R) projected onto the XZ plane.
        # At 0° yaw the marker +X aligns with camera +X → atan2(0, 1) = 0°.
        rot_mat, _ = cv2.Rodrigues(rvec)
        mx = rot_mat[0, 0]
        mz = rot_mat[2, 0]
        yaw_deg = float(math.degrees(math.atan2(mz, mx)))

        c = corners[i][0].tolist()

        # Horizontal offset of marker center from frame center, in mm.
        # tvec[0] is the X translation in camera space (positive = right).
        offset_x_mm = float(tvec[0])

        results.append({
            "id": int(marker_id),
            "distance_mm": round(distance_mm, 1),
            "offset_x_mm": round(offset_x_mm, 1),
            "yaw_deg": round(yaw_deg, 1),
            "corners": c,
        })
    return results
