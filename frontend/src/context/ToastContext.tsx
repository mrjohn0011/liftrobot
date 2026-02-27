import { createContext, useCallback, useContext, useState, type ReactNode } from 'react';

interface ToastState {
  message: string;
  visible: boolean;
}

interface ToastCtx extends ToastState {
  showToast: (msg: string) => void;
}

const ToastContext = createContext<ToastCtx | null>(null);

export function ToastProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<ToastState>({ message: '', visible: false });

  const showToast = useCallback((message: string) => {
    setState({ message, visible: true });
    setTimeout(() => setState(s => ({ ...s, visible: false })), 2000);
  }, []);

  return (
    <ToastContext.Provider value={{ ...state, showToast }}>
      {children}
    </ToastContext.Provider>
  );
}

export function useToast(): ToastCtx {
  const ctx = useContext(ToastContext);
  if (!ctx) throw new Error('useToast must be inside ToastProvider');
  return ctx;
}
