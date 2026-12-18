import { useCallback, useEffect, useRef, useState } from 'react';
import type { AccessMode, WSMessage } from '../types/note';
import { checkLimits } from '../lib/limits';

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
  const [limitError, setLimitError] = useState<string | null>(null);

  const senderIdRef = useRef<string>(newSenderId());
  const socketRef = useRef<WebSocket | null>(null);
  const debounceRef = useRef<number | null>(null);
  const pendingRef = useRef<{ title: string; content: string } | null>(null);
  const queuedOfflineRef = useRef<boolean>(false);
  const stateRef = useRef({ title: '', content: '' });

  stateRef.current = { title, content };

  const flushPending = useCallback(() => {
    const socket = socketRef.current;
    const payload = pendingRef.current;
    if (!payload || !socket || socket.readyState !== WebSocket.OPEN) {
      if (payload) queuedOfflineRef.current = true;
      return false;
    }
    socket.send(
      JSON.stringify({
        type: 'CONTENT_UPDATE',
        payload: { ...payload, sender_id: senderIdRef.current },
      }),
    );
    pendingRef.current = null;
    queuedOfflineRef.current = false;
    return true;
  }, []);

  const handleMessage = useCallback(
    (msg: WSMessage) => {
      switch (msg.type) {
        case 'INIT_STATE': {
          const p = msg.payload as { title?: string; content?: string; active_users?: number };
          setActiveUsers(p.active_users ?? 1);
          // Jika ada ketikan lokal yang tertahan saat koneksi putus/reconnect, jangan timpa dengan INIT_STATE lama;
          // segera kirimkan antrean lokal ke server setelah socket aktif kembali.
          if (accessMode === 'EDIT' && queuedOfflineRef.current && pendingRef.current) {
            setSyncStatus('SYNCING');
            flushPending();
            break;
          }
          setTitle(p.title ?? '');
          setContent(p.content ?? '');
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
    },
    [accessMode, flushPending],
  );

  useEffect(() => {
    if (!enabled) return;

    let disposed = false;
    let retry = 0;
    let reconnectTimer: number | undefined;
    let socket: WebSocket | null = null;

    const open = () => {
      if (disposed) return;
      const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
      const url = `${proto}://${window.location.host}/ws/notes/${slug}`;
      // Kirim ws_token lewat Sec-WebSocket-Protocol (bukan query string) agar tidak bocor di URL/log.
      socket = token ? new WebSocket(url, ['notely', `notely-token.${token}`]) : new WebSocket(url);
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
      socket.onclose = (event) => {
        if (event.code === 1009) setLimitError('Perubahan terakhir ditolak server karena melebihi batas ukuran.');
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
      const socket = socketRef.current;
      if (!socket || socket.readyState !== WebSocket.OPEN) {
        queuedOfflineRef.current = true;
        setSyncStatus('OFFLINE');
        return;
      }
      setSyncStatus('SYNCING');
      if (debounceRef.current) window.clearTimeout(debounceRef.current);
      debounceRef.current = window.setTimeout(() => {
        flushPending();
      }, 300);
    },
    [accessMode, flushPending],
  );

  // Semua perubahan lokal lewat sini. Perubahan yang melewati batas server ditolak di klien,
  // karena server akan menutup koneksi dan klien kembali ke state tersimpan terakhir.
  const applyLocal = useCallback(
    (nextTitle: string, nextContent: string) => {
      const err = checkLimits(nextTitle, nextContent);
      setLimitError(err);
      if (err) return;
      setTitle(nextTitle);
      setContent(nextContent);
      sendUpdate({ title: nextTitle, content: nextContent });
    },
    [sendUpdate],
  );

  const updateTitle = useCallback((value: string) => applyLocal(value, stateRef.current.content), [applyLocal]);

  const updateContent = useCallback((value: string) => applyLocal(stateRef.current.title, value), [applyLocal]);

  const updateAll = applyLocal;

  const insertText = useCallback(
    (text: string) => {
      const current = stateRef.current.content;
      const next = current.length > 0 && !current.endsWith('\n') ? `${current}\n${text}` : `${current}${text}`;
      applyLocal(stateRef.current.title, next);
    },
    [applyLocal],
  );

  return {
    title,
    content,
    connected,
    activeUsers,
    syncStatus,
    limitError,
    updateTitle,
    updateContent,
    updateAll,
    insertText,
  };
}
