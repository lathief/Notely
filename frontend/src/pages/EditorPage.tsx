import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { api, ApiError } from '../api/client';
import Editor from '../components/Editor';
import ShareModal from '../components/ShareModal';
import PasswordGate from '../components/PasswordGate';
import NotFoundPage from './NotFoundPage';
import { useCollabNote } from '../hooks/useCollabNote';
import type { Note } from '../types/note';

export default function EditorPage() {
  const { slug = '' } = useParams();
  const navigate = useNavigate();
  const [note, setNote] = useState<Note | null>(null);
  const [unlocked, setUnlocked] = useState(false);
  const [error, setError] = useState<{ message: string; status: number } | null>(null);
  const [shareOpen, setShareOpen] = useState(false);
  const [isProtected, setIsProtected] = useState(false);
  const [wsToken, setWsToken] = useState<string | undefined>(undefined);
  const [createError, setCreateError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api
      .getNote(slug)
      .then((data) => {
        if (cancelled) return;
        setNote(data);
        setIsProtected(data.is_protected);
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
  const collab = useCollabNote({ slug, accessMode: 'EDIT', enabled: ready, token: wsToken });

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
          setIsProtected(true);
        }}
      />
    );
  }

  return (
    <>
      <Editor
        title={collab.title}
        content={collab.content}
        accessMode="EDIT"
        connected={collab.connected}
        activeUsers={collab.activeUsers}
        syncStatus={collab.syncStatus}
        onTitleChange={collab.updateTitle}
        onContentChange={collab.updateContent}
        onReplaceAll={collab.updateAll}
        onOpenShare={() => setShareOpen(true)}
        notice={collab.limitError ?? createError}
        onCreateNew={async () => {
          try {
            setCreateError(null);
            const created = await api.createNote();
            navigate(`/e/${created.edit_slug ?? created.view_slug}`);
          } catch (err) {
            setCreateError(err instanceof Error ? err.message : 'Gagal membuat catatan');
          }
        }}
      />
      {shareOpen && note.edit_slug && (
        <ShareModal
          editSlug={note.edit_slug}
          viewSlug={note.view_slug}
          isProtected={isProtected}
          onClose={() => setShareOpen(false)}
          onSettingsSaved={(protectedNow) => setIsProtected(protectedNow)}
        />
      )}
    </>
  );
}
