import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import HomePage from './pages/HomePage';
import NewNotePage from './pages/NewNotePage';
import EditorPage from './pages/EditorPage';
import ViewerPage from './pages/ViewerPage';
import NotFoundPage from './pages/NotFoundPage';

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/new" element={<NewNotePage />} />
        <Route path="/e/:slug" element={<EditorPage />} />
        <Route path="/v/:slug" element={<ViewerPage />} />
        <Route path="/404" element={<NotFoundPage message="Halaman tidak ditemukan." />} />
        <Route path="*" element={<Navigate to="/404" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
