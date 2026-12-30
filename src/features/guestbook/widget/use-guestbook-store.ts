import { create } from 'zustand';

interface GuestbookWidgetState {
  isOpen: boolean;
  toggleWidget: () => void;
}

const useGuestbookStore = create<GuestbookWidgetState>()((set) => ({
  isOpen: false,
  toggleWidget: () => set((state) => ({ isOpen: !state.isOpen })),
}));

export default useGuestbookStore;
