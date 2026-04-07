import { useRef } from "react";
import type React from "react";
import { robotApi } from "../api/robot";
import { useRobotBusy } from "../context/RobotStateContext";
import { useToast } from "../context/ToastContext";
import { useArrowKeys } from "./useArrowKeys";

const SERVO_STEP = 30;

export function useServo(angleRef: React.RefObject<number>, setAngle: (a: number) => void) {
  const { showToast } = useToast();
  const busy = useRobotBusy();
  const busyRef = useRef(busy);
  busyRef.current = busy;

  const moveBy = (delta: number) => {
    if (busyRef.current) return;
    const next = Math.min(180, Math.max(0, (angleRef.current ?? 90) + delta));
    setAngle(next);
    robotApi.servo(next);
    showToast(`Сервопривод: ${next}°`);
  };

  useArrowKeys({
    ArrowLeft:  () => moveBy(-SERVO_STEP),
    ArrowRight: () => moveBy(+SERVO_STEP),
  });

  return {
    mutate: (angle: number) => {
      robotApi.servo(angle);
      showToast(`Сервопривод: ${angle}°`);
    },
    moveBy,
    servoStep: SERVO_STEP,
  };
}
