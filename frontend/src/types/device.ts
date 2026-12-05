import type { AccessMode } from './note';

export interface DeviceNoteItem {
  note_id: string;
  /** edit_slug bila perangkat pernah mengedit, selain itu view_slug */
  slug: string;
  role: AccessMode;
  title: string;
  is_protected: boolean;
  expires_at: string | null;
  last_edited_at: string;
  last_opened_at: string;
  tags: string[];
  /** Hanya pada hasil pencarian untuk catatan tanpa password */
  snippet?: string | null;
}

export interface TagCount {
  tag: string;
  count: number;
}

export interface DeviceNotePage {
  items: DeviceNoteItem[];
  total: number;
  limit: number;
  offset: number;
}
