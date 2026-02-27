import { useMutation } from '@tanstack/react-query';
import { robotApi } from '../api/robot';
import { useToast } from '../context/ToastContext';

export function useServo() {
  const { showToast } = useToast();
  return useMutation({
    mutationFn: (angle: number) => robotApi.servo(angle),
    onSuccess: (_data, angle) => showToast(`Сервопривод: ${angle}°`),
    onError: (err: Error) => showToast(`Ошибка: ${err.message}`),
  });
}
