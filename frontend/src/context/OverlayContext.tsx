import { createContext, useContext, useState, useEffect } from 'react';

interface OverlayContextValue {
  overlayVisible: boolean;
  setOverlayVisible: (v: boolean) => void;
}

const OverlayContext = createContext<OverlayContextValue | null>(null);

export function OverlayProvider({ children }: { children: React.ReactNode }) {
  const [overlayVisible, setOverlayVisible] = useState(false);

  useEffect(() => {
    document.body.style.overflow = overlayVisible ? 'hidden' : '';
  }, [overlayVisible]);

  return (
    <OverlayContext.Provider value={{ overlayVisible, setOverlayVisible }}>
      {children}
    </OverlayContext.Provider>
  );
}

export function useOverlay() {
  return useContext(OverlayContext)!;
}
