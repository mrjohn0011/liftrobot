import { useState, useEffect } from 'react';
import constate from 'constate';

function useOverlayState() {
  const [overlayVisible, setOverlayVisible] = useState(false);

  useEffect(() => {
    document.body.style.overflow = overlayVisible ? 'hidden' : '';
  }, [overlayVisible]);

  return { overlayVisible, setOverlayVisible };
}

export const [OverlayProvider, useOverlay] = constate(useOverlayState);
