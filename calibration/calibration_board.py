import cv2
import numpy as np

# --- НАСТРОЙКИ ---
# Количество ВНУТРЕННИХ углов (на один меньше, чем количество квадратов)
# Если квадратов 10x7, то углов будет 9x6
BOARD_SIZE = (9, 6) 
# Размер одного квадрата в пикселях на экране
SQUARE_PIXELS = 100 

def show_chessboard():
    # Создаем белое полотно
    # Добавляем отступы (рамку), чтобы края доски были четко видны
    width = (BOARD_SIZE[0] + 1) * SQUARE_PIXELS
    height = (BOARD_SIZE[1] + 1) * SQUARE_PIXELS
    img = np.ones((height, width), dtype=np.uint8) * 255

    # Рисуем черные квадраты
    for y in range(BOARD_SIZE[1] + 1):
        for x in range(BOARD_SIZE[0] + 1):
            if (x + y) % 2 == 0:
                start_x = x * SQUARE_PIXELS
                start_y = y * SQUARE_PIXELS
                cv2.rectangle(img, (start_x, start_y), 
                              (start_x + SQUARE_PIXELS, start_y + SQUARE_PIXELS), 
                              0, -1)

    cv2.namedWindow("Calibration Board", cv2.WND_PROP_FULLSCREEN)
    cv2.setWindowProperty("Calibration Board", cv2.WND_PROP_FULLSCREEN, cv2.WINDOW_FULLSCREEN)
    
    print("Доска выведена на экран.")
    print("ВАЖНО: Измерьте один квадрат линейкой и запишите размер в мм!")
    print("Нажмите любую клавишу для выхода.")
    
    cv2.imshow("Calibration Board", img)
    cv2.waitKey(0)
    cv2.destroyAllWindows()

if __name__ == "__main__":
    show_chessboard()