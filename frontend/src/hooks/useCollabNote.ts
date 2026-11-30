import { useCallback, useEffect, useRef, useState } from 'react';
import type { AccessMode, WSMessage } from '../types/note';

export type SyncStatus = 'IDLE' | 'SYNCING' | 'SAVED' | 'OFFLINE';

// crypto.randomUUID hanya tersedia di secure context (HTTPS/localhost)
function newSenderId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return `user-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`;
}

interface Options {
  slug: string;
  accessMode: AccessMode;
  enabled?: boolean;
  token?: string;
}

export function useCollabNote({ slug, accessMode, enabled = true, token }: Options) {
  const [title, setTitle] = useState('');
  const [content, setContent] = useState('');
  const [connected, setConnected] = useState(false);
  const [activeUsers, setActiveUsers] = useState(0);
  const [syncStatus, setSyncStatus] = useState<SyncStatus>('IDLE');

  const senderIdRef = useRef<string>(newSenderId());
  const socketRef = useRef<WebSocket | null>(null);
  const debounceRef = useRef<number | null>(null);
  const pendingRef = useRef<{ title: string; content: string } | null>(null);
  const stateRef = useRef({ title: '', content: '' });

  stateRef.current = { title, content };

  const handleMessage = useCallback((msg: WSMessage) => {
    switch (msg.type) {
      case 'INIT_STATE': {
        const p = msg.payload as { title?: string; content?: string; active_users?: number };
        setTitle(p.title ?? '');
        setContent(p.content ?? '');
        setActiveUsers(p.active_users ?? 1);
        setSyncStatus('SAVED');
        break;
      }
      case 'CONTENT_BROADCAST': {
        const p = msg.payload as { title?: string; content?: string; sender_id?: string };
        if (p.sender_id !== senderIdRef.current) {
          setTitle(p.title ?? '');
          setContent(p.content ?? '');
        }
        break;
      }
      case 'PRESENCE_UPDATE': {
        const p = msg.payload as { active_users?: number };
        setActiveUsers(p.active_users ?? 0);
        break;
      }
      case 'SYNC_SAVED':
        setSyncStatus('SAVED');
        break;
    }
  }, []);

  useEffect(() => {
    if (!enabled) return;

    let disposed = false;
    let retry = 0;
    let reconnectTimer: number | undefined;
    let socket: WebSocket | null = null;

    const open = () => {
      if (disposed) return;
      const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
      const query = token ? `?token=${encodeURIComponent(token)}` : '';
      socket = new WebSocket(`${proto}://${window.location.host}/ws/notes/${slug}${query}`);
      socketRef.current = socket;

      socket.onopen = () => {
        retry = 0;
        setConnected(true);
        setSyncStatus((s) => (s === 'OFFLINE' ? 'IDLE' : s));
      };
      socket.onmessage = (event) => {
        try {
          handleMessage(JSON.parse(event.data) as WSMessage);
        } catch {
          /* abaikan payload rusak */
        }
      };
      socket.onerror = () => socket?.close();
      socket.onclose = () => {
        setConnected(false);
        setSyncStatus('OFFLINE');
        if (disposed) return;
        retry += 1;
        const delay = Math.min(1000 * 2 ** (retry - 1), 15000);
        reconnectTimer = window.setTimeout(open, delay);
      };
    };

    open();

    return () => {
      disposed = true;
      if (reconnectTimer) window.clearTimeout(reconnectTimer);
      socket?.close();
      socketRef.current = null;
      if (debounceRef.current) window.clearTimeout(debounceRef.current);
    };
  }, [enabled, slug, token, handleMessage]);

  // Kirim sisa perubahan saat tab ditutup
  useEffect(() => {
    const flush = () => {
      const socket = socketRef.current;
      const payload = pendingRef.current;
      if (!payload || !socket || socket.readyState !== WebSocket.OPEN) return;
      socket.send(
        JSON.stringify({
          type: 'CONTENT_UPDATE',
          payload: { ...payload, sender_id: senderIdRef.current },
        }),
      );
    };
    window.addEventListener('beforeunload', flush);
    return () => window.removeEventListener('beforeunload', flush);
  }, []);

  const sendUpdate = useCallback(
    (next: { title: string; content: string }) => {
      if (accessMode !== 'EDIT') return;
      pendingRef.current = next;
      setSyncStatus('SYNCING');
      if (debounceRef.current) window.clearTimeout(debounceRef.current);
      debounceRef.current = window.setTimeout(() => {
        const socket = socketRef.current;
        const payload = pendingRef.current;
        if (!payload || !socket || socket.readyState !== WebSocket.OPEN) return;
        socket.send(
          JSON.stringify({
            type: 'CONTENT_UPDATE',
            payload: { ...payload, sender_id: senderIdRef.current },
          }),
        );
      }, 300);
    },
    [accessMode],
  );

  const updateTitle = useCallback(
    (value: string) => {
      setTitle(value);
      sendUpdate({ title: value, content: stateRef.current.content });
    },
    [sendUpdate],
  );

  const updateContent = useCallback(
    (value: string) => {
      setContent(value);
      sendUpdate({ title: stateRef.current.title, content: value });
    },
    [sendUpdate],
  );

  const updateAll = useCallback(
    (nextTitle: string, nextContent: string) => {
      setTitle(nextTitle);
      setContent(nextContent);
      sendUpdate({ title: nextTitle, content: nextContent });
    },
    [sendUpdate],
  );

  const insertText = useCallback(
    (text: string) => {
      const current = stateRef.current.content;
      const next = current.length > 0 && !current.endsWith('\n') ? `${current}\n${text}` : `${current}${text}`;
      setContent(next);
      sendUpdate({ title: stateRef.current.title, content: next });
    },
    [sendUpdate],
  );

  return {
    title,
    content,
    connected,
    activeUsers,
    syncStatus,
    updateTitle,
    updateContent,
    updateAll,
    insertText,
  };
}
