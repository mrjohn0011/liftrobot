import { useRef } from "react";
import type React from "react";
import { robotApi } from "../api/robot";
import { useRobotBusy } from "../context/RobotStateContext";
import { useToast } from "../context/ToastContext";
import { useArrowKeys } from "./useArrowKeys";

export function useCarriage(mmRef: React.RefObject<number>) {
  const { showToast } = useToast();
  const busy = useRobotBusy();
  const busyRef = useRef(busy);
  busyRef.current = busy;

  const move = (direction: 'up' | 'down') => {
    if (busyRef.current) return;
    const mm = mmRef.current ?? 10;
    if (direction === 'up') {
      robotApi.carriageUp(mm);
      showToast(`Каретка вверх ${mm} мм`);
    } else {
      robotApi.carriageDown(mm);
      showToast(`Каретка вниз ${mm} мм`);
    }
  };

  useArrowKeys({
    ArrowUp:   () => move('up'),
    ArrowDown: () => move('down'),
  });

  return {
    up:   { mutate: () => move('up') },
    down: { mutate: () => move('down') },
  };
}
