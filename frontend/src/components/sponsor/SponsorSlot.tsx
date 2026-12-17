import type { SponsorSlot as Slot } from '@/lib/sponsors';
import type { SponsorCardVariant } from './SponsorCard';

interface SponsorSlotProps {
  slot: Slot;
  variant?: SponsorCardVariant;
  className?: string;
}

// Clean preserves callers but never renders commercial placements or requests them.
export default function SponsorSlot(_props: SponsorSlotProps) {
  return null;
}
