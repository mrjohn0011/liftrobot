import { useMutation } from '@tanstack/react-query';
import { robotApi } from '../api/robot';
import { useToast } from '../context/ToastContext';

export function useCarriage() {
  const { showToast } = useToast();

  const up = useMutation({
    mutationFn: (mm: number) => robotApi.carriageUp(mm),
    onSuccess: (_data, mm) => showToast(`Каретка вверх ${mm} мм`),
    onError: (err: Error) => showToast(`Ошибка: ${err.message}`),
  });

  const down = useMutation({
    mutationFn: (mm: number) => robotApi.carriageDown(mm),
    onSuccess: (_data, mm) => showToast(`Каретка вниз ${mm} мм`),
    onError: (err: Error) => showToast(`Ошибка: ${err.message}`),
  });

  return { up, down };
}
