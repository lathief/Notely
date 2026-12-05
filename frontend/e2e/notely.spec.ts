import { expect, test } from '@playwright/test';
import { editorArea, newDeviceId, seedNote, useDevice } from './helpers';

test('pengguna baru: / membuat catatan, ketikan tersimpan ke database, dan catatan muncul di daftar', async ({ page, request }) => {
  await page.goto('/');
  await expect(page).toHaveURL(/\/e\/[A-Za-z0-9]+$/);
  const slug = page.url().split('/e/')[1];

  await page.getByPlaceholder('Untitled Note').fill('Notulen E2E');
  await editorArea(page).click();
  await page.keyboard.type('Rapat evaluasi mingguan');

  // flush ke MySQL berjalan 2 detik setelah ketikan terakhir
  await expect
    .poll(async () => ((await (await request.get(`/api/v1/notes/${slug}`)).json()) as { content: string }).content)
    .toBe('Rapat evaluasi mingguan');

  await page.reload();
  await expect(editorArea(page)).toContainText('Rapat evaluasi mingguan');
  await expect(page.getByPlaceholder('Untitled Note')).toHaveValue('Notulen E2E');

  await page.goto('/');
  await expect(page.getByRole('link', { name: /Notulen E2E/ })).toBeVisible();
});

test('toolbar Markdown dan pintasan memformat teks terpilih, undo mengembalikannya', async ({ page }) => {
  await page.goto('/');
  await expect(page).toHaveURL(/\/e\//);
  await editorArea(page).click();
  await page.keyboard.type('halo');

  await page.keyboard.press('ControlOrMeta+a');
  await page.getByRole('button', { name: 'Tebal' }).click();
  await expect(editorArea(page)).toHaveText('**halo**');

  await page.keyboard.press('ControlOrMeta+z');
  await expect(editorArea(page)).toHaveText('halo');

  await page.keyboard.press('ControlOrMeta+a');
  await page.keyboard.press('ControlOrMeta+b');
  await expect(editorArea(page)).toHaveText('**halo**');
});

test('daftar: cari dengan penanda kata, filter tag, tambah/hapus tag, dan lepas dari daftar', async ({ page, request }) => {
  const device = newDeviceId();
  await useDevice(page, device);
  await seedNote(request, device, { title: 'Resep nasi goreng', content: 'Nasi goreng kampung dengan telur', tags: ['pribadi'] });
  await seedNote(request, device, { title: 'Notulen rapat', content: 'Rapat evaluasi kinerja bulanan', tags: ['kerja'] });

  await page.goto('/');
  const rows = page.locator('ul li');
  await expect(rows).toHaveCount(2);

  const search = page.getByLabel('Cari catatan');
  await search.fill('KINERJA'); // isi catatan, tanpa membedakan huruf besar/kecil
  await expect(rows).toHaveCount(1);
  await expect(rows.locator('mark').first()).toHaveText(/kinerja/i);

  // "rapat" mengandung token ngram "at" yang dibuang stopword FULLTEXT bawaan InnoDB: harus tetap ketemu
  await search.fill('rapat');
  await expect(rows).toHaveCount(1);
  await expect(page.getByRole('link', { name: /Notulen/ })).toBeVisible();

  await search.fill('zzzz');
  await expect(page.getByText('Tidak ada catatan yang cocok')).toBeVisible();
  await search.fill('');
  await expect(rows).toHaveCount(2);

  await page.getByRole('button', { name: 'kerja (1)' }).click();
  await expect(rows).toHaveCount(1);
  await expect(page.getByRole('link', { name: /Notulen rapat/ })).toBeVisible();
  await page.getByRole('button', { name: 'Semua' }).click();
  await expect(rows).toHaveCount(2);

  const resep = rows.filter({ hasText: 'Resep nasi goreng' });
  await resep.getByRole('button', { name: '+ Tag' }).click();
  await page.getByLabel('Nama tag').fill('#Makan Siang');
  await page.keyboard.press('Enter');
  await expect(page.getByRole('button', { name: 'makan-siang (1)' })).toBeVisible(); // dinormalkan server
  await page.getByRole('button', { name: 'Hapus tag makan-siang' }).click();
  await expect(page.getByRole('button', { name: /^makan-siang/ })).toHaveCount(0);

  page.once('dialog', (d) => void d.accept());
  await page.getByRole('button', { name: /Hapus Resep nasi goreng dari daftar/ }).click();
  await expect(rows).toHaveCount(1);
  await page.reload();
  await expect(rows).toHaveCount(1);
});

test('kolaborasi: ketikan penulis tampil real-time di tautan baca, dan pembaca tidak bisa mengubah', async ({ browser, request }) => {
  const note = await seedNote(request, newDeviceId(), { title: 'Kolaborasi', content: '' });
  const writer = await (await browser.newContext()).newPage();
  const reader = await (await browser.newContext()).newPage();

  await writer.goto(`/e/${note.edit_slug}`);
  await reader.goto(`/v/${note.view_slug}`);
  await expect(writer.getByText('2 aktif')).toBeVisible();
  await expect(reader.getByText('2 aktif')).toBeVisible();

  await editorArea(writer).click();
  await writer.keyboard.type('halo dari penulis');
  await expect(editorArea(reader)).toContainText('halo dari penulis');

  await editorArea(reader).click();
  await reader.keyboard.type('XXX');
  await expect(editorArea(reader)).not.toContainText('XXX');
  await expect(editorArea(writer)).not.toContainText('XXX');
});

test('kode perangkat: dipakai di browser lain menampilkan daftar yang sama, QR tampil, dan kode tersimpan', async ({ page, browser, request }) => {
  const device = newDeviceId();
  await useDevice(page, device);
  await seedNote(request, device, { title: 'Catatan A', content: 'isi a' });
  await seedNote(request, device, { title: 'Catatan B', content: 'isi b' });

  await page.goto('/');
  await page.getByRole('button', { name: 'Perangkat' }).click();
  await expect(page.getByTestId('device-code')).not.toContainText(device); // disamarkan bawaan
  await expect(page.getByRole('img', { name: 'Kode QR dari kode perangkat' })).toHaveCount(0);
  await page.getByRole('button', { name: 'Tampilkan' }).click();
  await expect(page.getByTestId('device-code')).toHaveText(device);
  await expect(page.getByRole('img', { name: 'Kode QR dari kode perangkat' })).toBeVisible();

  // perangkat lain: kunjungan pertama membuat catatan sendiri, lalu memakai kode di atas
  const other = await (await browser.newContext()).newPage();
  await other.goto('/');
  await expect(other).toHaveURL(/\/e\//);
  await other.goto('/');
  await expect(other.locator('ul li')).toHaveCount(1);

  await other.getByRole('button', { name: 'Perangkat' }).click();
  await other.getByLabel('Kode perangkat lain').fill(device.toUpperCase());
  other.once('dialog', (d) => void d.accept());
  await other.getByRole('button', { name: 'Pakai kode' }).click();
  await expect(other.getByText('Terhubung. 2 catatan ditemukan')).toBeVisible();
  await other.getByRole('button', { name: 'Tutup' }).click();

  await expect(other.locator('ul li')).toHaveCount(2);
  await expect(other.getByRole('link', { name: /Catatan A/ })).toBeVisible();
  await expect(other.getByRole('link', { name: /Catatan B/ })).toBeVisible();
  await other.reload();
  await expect(other.locator('ul li')).toHaveCount(2);
});

test('catatan berpassword: gerbang password, masuk daftar hanya setelah verifikasi, isinya tidak bisa dicari', async ({ page, request }) => {
  const device = newDeviceId();
  await useDevice(page, device);
  const note = await seedNote(request, newDeviceId(), { title: 'Rahasia', content: 'isi sangat penting', password: 'kuncirahasia' });
  const myList = async () =>
    ((await (await request.get('/api/v1/devices/me/notes', { headers: { 'X-Device-ID': device } })).json()) as { total: number }).total;

  await page.goto(`/e/${note.edit_slug}`);
  await expect(page.getByText('Catatan terkunci')).toBeVisible();
  await page.getByPlaceholder('Password').fill('salah');
  await page.getByRole('button', { name: 'Buka catatan' }).click();
  await expect(page.getByText('Password salah')).toBeVisible();
  expect(await myList()).toBe(0);

  await page.getByPlaceholder('Password').fill('kuncirahasia');
  await page.getByRole('button', { name: 'Buka catatan' }).click();
  await expect(editorArea(page)).toContainText('isi sangat penting');
  expect(await myList()).toBe(1);

  await page.goto('/');
  await expect(page.getByRole('link', { name: /Rahasia/ })).toBeVisible();
  await expect(page.getByText('Terkunci')).toBeVisible();
  const search = page.getByLabel('Cari catatan');
  await search.fill('sangat penting'); // ada di isi saja
  await expect(page.getByText('Tidak ada catatan yang cocok')).toBeVisible();
  await search.fill('rahasia'); // ada di judul
  await expect(page.getByRole('link', { name: /Rahasia/ })).toBeVisible();
});

test.describe('tema', () => {
  test.use({ colorScheme: 'light' });

  test('pilihan tema bertahan setelah muat ulang dan Sistem kembali mengikuti OS', async ({ page }) => {
    await page.goto('/404');
    const html = page.locator('html');
    await expect(html).not.toHaveClass(/dark/);

    await page.getByRole('button', { name: 'Tema: Sistem' }).click();
    await page.getByRole('button', { name: 'Tema: Terang' }).click();
    await expect(page.getByRole('button', { name: 'Tema: Gelap' })).toBeVisible();
    await expect(html).toHaveClass(/dark/);

    await page.reload();
    await expect(html).toHaveClass(/dark/);
    await expect(page.getByRole('button', { name: 'Tema: Gelap' })).toBeVisible();

    await page.getByRole('button', { name: 'Tema: Gelap' }).click();
    await expect(page.getByRole('button', { name: 'Tema: Sistem' })).toBeVisible();
    await expect(html).not.toHaveClass(/dark/);
  });
});
