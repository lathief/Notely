import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { api, ApiError } from '../api/client';
import Editor from '../components/Editor';
import PasswordGate from '../components/PasswordGate';
import NotFoundPage from './NotFoundPage';
import { useCollabNote } from '../hooks/useCollabNote';
import type { Note } from '../types/note';

export default function ViewerPage() {
  const { slug = '' } = useParams();
  const navigate = useNavigate();
  const [note, setNote] = useState<Note | null>(null);
  const [unlocked, setUnlocked] = useState(false);
  const [error, setError] = useState<{ message: string; status: number } | null>(null);
  const [wsToken, setWsToken] = useState<string | undefined>(undefined);

  useEffect(() => {
    let cancelled = false;
    api
      .getNote(slug)
      .then((data) => {
        if (cancelled) return;
        setNote(data);
        setUnlocked(!data.is_protected);
      })
      .catch((err: unknown) => {
        if (cancelled) return;
        if (err instanceof ApiError) {
          setError({ message: err.message, status: err.status });
        } else {
          setError({ message: 'Gagal memuat catatan', status: 500 });
        }
      });
    return () => {
      cancelled = true;
    };
  }, [slug]);

  const ready = Boolean(note && unlocked);
  const collab = useCollabNote({ slug, accessMode: 'VIEW', enabled: ready, token: wsToken });

  if (error) {
    return (
      <NotFoundPage
        message={
          error.status === 404
            ? 'Catatan tidak ditemukan.'
            : error.status === 410
              ? 'Catatan ini sudah kedaluwarsa.'
              : error.message
        }
      />
    );
  }

  if (!note) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-slate-100 text-sm text-slate-500 dark:bg-slate-950 dark:text-slate-400">
        Memuat catatan...
      </div>
    );
  }

  if (!unlocked) {
    return (
      <PasswordGate
        slug={slug}
        onVerified={(_note, token) => {
          setWsToken(token);
          setUnlocked(true);
        }}
      />
    );
  }

  return (
    <Editor
      title={collab.title}
      content={collab.content}
      accessMode="VIEW"
      connected={collab.connected}
      activeUsers={collab.activeUsers}
      syncStatus={collab.syncStatus}
      onTitleChange={() => undefined}
      onContentChange={() => undefined}
      onReplaceAll={() => undefined}
      onOpenShare={() => undefined}
      onCreateNew={async () => {
        const created = await api.createNote();
        navigate(`/e/${created.edit_slug ?? created.view_slug}`);
      }}
    />
  );
}
