import { useToast } from '../context/ToastContext';

export function Toast() {
  const { message, visible } = useToast();
  return (
    <div
      className={`fixed bottom-8 right-8 bg-blue-600 text-white px-6 py-3 rounded-2xl shadow-2xl pointer-events-none transition-transform duration-300 z-50 ${
        visible ? 'translate-y-0' : 'translate-y-24'
      }`}
    >
      {message}
    </div>
  );
}
