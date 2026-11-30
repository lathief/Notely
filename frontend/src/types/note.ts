export type AccessMode = 'EDIT' | 'VIEW';

export interface Note {
  id: string;
  edit_slug?: string;
  view_slug: string;
  title: string;
  content: string;
  version: number;
  expires_at: string | null;
  last_edited_at: string;
  created_at: string;
  updated_at: string;
  access_mode: AccessMode;
  is_protected: boolean;
}

export interface WSMessage {
  type: 'INIT_STATE' | 'CONTENT_BROADCAST' | 'PRESENCE_UPDATE' | 'SYNC_SAVED';
  payload: Record<string, unknown>;
  timestamp: string;
}
