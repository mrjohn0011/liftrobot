"""
Калибрует камеру по шахматной доске из папки с кадрами.
Результат сохраняется в server/calibration/calib.npz — его читает Go-сервер.

Настройки доски должны совпадать с calibration_board.py:
    BOARD_SIZE = (9, 6)  — внутренние углы
    SQUARE_MM  = 25      — физический размер квадрата в мм (измерьте линейкой!)

Запуск (из папки calibration/):
    python run_calibration.py [--images calib_images] [--out ../server/calibration/calib.npz]
"""
import argparse
import glob
import os

import cv2
import numpy as np

# ── Настройки доски ───────────────────────────────────────────────────────────
BOARD_SIZE = (9, 6)   # внутренние углы (cols, rows)
SQUARE_MM  = 25.0     # размер квадрата в мм — измерьте линейкой на экране!


def run(images_dir: str, out_path: str):
    pattern = os.path.join(images_dir, "*.jpg")
    paths = sorted(glob.glob(pattern))
    if not paths:
        print(f"Кадры не найдены в {images_dir!r}")
        return

    objp = np.zeros((BOARD_SIZE[0] * BOARD_SIZE[1], 3), np.float32)
    objp[:, :2] = np.mgrid[0:BOARD_SIZE[0], 0:BOARD_SIZE[1]].T.reshape(-1, 2)
    objp *= SQUARE_MM

    obj_points = []
    img_points = []
    img_size = None
    found = 0

    for path in paths:
        img = cv2.imread(path)
        gray = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)
        if img_size is None:
            img_size = (gray.shape[1], gray.shape[0])

        ret, corners = cv2.findChessboardCorners(gray, BOARD_SIZE, None)
        if not ret:
            print(f"  пропущен (углы не найдены): {os.path.basename(path)}")
            continue

        corners = cv2.cornerSubPix(
            gray, corners, (11, 11), (-1, -1),
            (cv2.TERM_CRITERIA_EPS | cv2.TERM_CRITERIA_MAX_ITER, 30, 0.001),
        )
        obj_points.append(objp)
        img_points.append(corners)
        found += 1
        print(f"  OK: {os.path.basename(path)}")

    if found < 5:
        print(f"\nСлишком мало подходящих кадров ({found}). Нужно минимум 5.")
        return

    print(f"\nКалибровка по {found} кадрам...")
    ret, camera_matrix, dist_coeffs, rvecs, tvecs = cv2.calibrateCamera(
        obj_points, img_points, img_size, None, None
    )

    # Средняя ошибка репроекции — чем меньше, тем лучше (цель < 1.0 px)
    total_err = 0.0
    for i in range(len(obj_points)):
        projected, _ = cv2.projectPoints(obj_points[i], rvecs[i], tvecs[i], camera_matrix, dist_coeffs)
        total_err += cv2.norm(img_points[i], projected, cv2.NORM_L2) / len(projected)
    mean_err = total_err / len(obj_points)

    print(f"RMS reprojection error: {ret:.4f} px")
    print(f"Mean reprojection error: {mean_err:.4f} px")
    print(f"\nCamera matrix:\n{camera_matrix}")
    print(f"\nDistortion coefficients:\n{dist_coeffs.ravel()}")

    np.savez(out_path, camera_matrix=camera_matrix, dist_coeffs=dist_coeffs)
    print(f"\nСохранено в {out_path!r}")
    print("Go-сервер подхватит эти данные автоматически при следующем запуске.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--images", default="calib_images", help="папка с кадрами")
    parser.add_argument("--out",    default="../server/calibration/calib.npz", help="файл для сохранения результата")
    args = parser.parse_args()
    run(args.images, args.out)
