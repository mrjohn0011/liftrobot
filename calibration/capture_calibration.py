"""
Подключается к /cam/stream WebSocket и сохраняет кадры для калибровки.
Нажмите ПРОБЕЛ — сохранить кадр, Q — выйти.

Запуск:
    python capture_calibration.py [--host localhost:8000] [--out calib_images]
"""
import argparse
import asyncio
import os
import time

import cv2
import numpy as np
import websockets


async def capture(host: str, out_dir: str):
    os.makedirs(out_dir, exist_ok=True)
    existing = len([f for f in os.listdir(out_dir) if f.endswith(".jpg")])
    count = existing
    print(f"Сохранённых кадров: {count}  |  папка: {out_dir}")
    print("ПРОБЕЛ — сохранить кадр   Q — выйти")

    uri = f"ws://{host}/cam/stream"
    latest_frame: np.ndarray | None = None

    async with websockets.connect(uri) as ws:
        await ws.send("")  # trigger immediate status message (server ignores it)

        async def receiver():
            nonlocal latest_frame
            async for msg in ws:
                if isinstance(msg, bytes):
                    arr = np.frombuffer(msg, dtype=np.uint8)
                    frame = cv2.imdecode(arr, cv2.IMREAD_COLOR)
                    if frame is not None:
                        latest_frame = frame
                # text messages (cam_status / aruco_data) — ignore

        recv_task = asyncio.create_task(receiver())

        try:
            while True:
                if latest_frame is not None:
                    cv2.imshow("Capture — SPACE save, Q quit", latest_frame)

                key = cv2.waitKey(30) & 0xFF
                if key == ord("q") or key == 27:
                    break
                if key == ord(" ") and latest_frame is not None:
                    count += 1
                    path = os.path.join(out_dir, f"calib_{count:03d}.jpg")
                    cv2.imwrite(path, latest_frame)
                    print(f"  [{count}] сохранён: {path}")

                await asyncio.sleep(0.01)
        finally:
            recv_task.cancel()
            cv2.destroyAllWindows()

    print(f"\nИтого кадров: {count}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--host", default="localhost:8000", help="адрес сервера (host:port)")
    parser.add_argument("--out", default="calib_images", help="папка для сохранения кадров")
    args = parser.parse_args()
    asyncio.run(capture(args.host, args.out))
