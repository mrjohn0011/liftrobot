import { robotApi } from "../api/robot";
import { useToast } from "../context/ToastContext";

export function useCarriage() {
  const { showToast } = useToast();

  return {
    up: {
      mutate: (mm: number) => {
        robotApi.carriageUp(mm);
        showToast(`Каретка вверх ${mm} мм`);
      },
    },
    down: {
      mutate: (mm: number) => {
        robotApi.carriageDown(mm);
        showToast(`Каретка вниз ${mm} мм`);
      },
    },
  };
}
