'use client';

import {
  createContext,
  ReactNode,
  useCallback,
  useEffect,
  useState,
} from 'react';
import dynamic from 'next/dynamic';

interface CommandPaletteContextType {
  openPalette: () => void;
  preloadPalette: () => void;
}

const LazyCommandPalette = dynamic(() => import('./command-palette'), {
  ssr: false,
});

export const CommandPaletteContext = createContext<CommandPaletteContextType>({
  openPalette: () => {},
  preloadPalette: () => {},
});

interface CommandPaletteProviderProps {
  children: ReactNode;
}

export const CommandPaletteProvider = ({
  children,
}: CommandPaletteProviderProps) => {
  const [isOpen, setOpen] = useState(false);
  const [shouldRenderPalette, setShouldRenderPalette] = useState(false);

  const preloadPalette = useCallback(() => {
    setShouldRenderPalette(true);
  }, []);

  const openPalette = useCallback(() => {
    preloadPalette();
    setOpen(true);
  }, [preloadPalette]);

  const closePalette = useCallback(() => {
    setOpen(false);
  }, []);

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key.toLowerCase() === 'k' && (event.metaKey || event.ctrlKey)) {
        event.preventDefault();
        openPalette();
        return;
      }

      if (event.key === 'Escape') {
        closePalette();
      }
    };

    window.addEventListener('keydown', handleKeyDown);

    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [closePalette, openPalette]);

  return (
    <CommandPaletteContext.Provider value={{ openPalette, preloadPalette }}>
      {children}
      {shouldRenderPalette ? (
        <LazyCommandPalette isOpen={isOpen} onClose={closePalette} />
      ) : null}
    </CommandPaletteContext.Provider>
  );
};
