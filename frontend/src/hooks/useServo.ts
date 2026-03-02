import { robotApi } from "../api/robot";
import { useToast } from "../context/ToastContext";

export function useServo() {
  const { showToast } = useToast();

  return {
    mutate: (angle: number) => {
      robotApi.servo(angle);
      showToast(`Сервопривод: ${angle}°`);
    },
  };
}
