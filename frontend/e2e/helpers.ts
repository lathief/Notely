import { expect, type APIRequestContext, type Page } from '@playwright/test';

export const newDeviceId = () => crypto.randomUUID();

/** Memasang kode perangkat tertentu di browser sebelum halaman mana pun dimuat. */
export async function useDevice(page: Page, id: string) {
  await page.addInitScript((v) => localStorage.setItem('notely-device-id', v), id);
}

export interface SeededNote {
  id: string;
  edit_slug: string;
  view_slug: string;
}

/** Membuat catatan lewat API atas nama sebuah perangkat, lengkap dengan isi, tag, dan password opsional. */
export async function seedNote(
  request: APIRequestContext,
  device: string,
  o: { title: string; content: string; tags?: string[]; password?: string },
): Promise<SeededNote> {
  const headers = { 'X-Device-ID': device };
  const created = await request.post('/api/v1/notes', { headers });
  expect(created.status(), 'POST /notes').toBe(201);
  const note = (await created.json()) as SeededNote;

  const saved = await request.put(`/api/v1/notes/${note.edit_slug}`, {
    headers,
    data: { title: o.title, content: o.content, version: 1 },
  });
  expect(saved.status(), 'PUT /notes').toBe(200);

  for (const tag of o.tags ?? []) {
    const res = await request.post(`/api/v1/devices/me/notes/${note.id}/tags`, { headers, data: { tag } });
    expect(res.status(), `tag ${tag}`).toBe(200);
  }
  if (o.password) {
    const res = await request.patch(`/api/v1/notes/${note.edit_slug}/settings`, { headers, data: { password: o.password } });
    expect(res.status(), 'PATCH settings').toBe(200);
  }
  return note;
}

/** Area teks CodeMirror pada halaman editor atau viewer. */
export const editorArea = (page: Page) => page.locator('.cm-content');
