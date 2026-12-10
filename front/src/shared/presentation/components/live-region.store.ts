import { create } from 'zustand';

interface LiveRegionState {
  message: string;
  announce: (message: string) => void;
  clear: () => void;
}

/** UI state only (ADR 0017): the text of the one polite live region. */
export const useLiveRegionStore = create<LiveRegionState>((set) => ({
  message: '',
  announce: (message) => set({ message }),
  clear: () => set({ message: '' }),
}));
