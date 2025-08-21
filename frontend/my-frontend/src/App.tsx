import { useEffect, useState } from 'react';
import './App.css'
import Home from './pages/Home';
import { BrowserRouter, Routes, Route } from 'react-router-dom';
import type { Book } from './Interfaces/BookInterface';
import NavBar from './components/NavBar';

function App() {
  const [books, setBooks] = useState<Book[]>([]);
  const [favorites, setFavorites] = useState<Book[]>([]);

  return (

    <BrowserRouter>
    <NavBar />
      <Routes>
        <Route path='/' element={<Home books={books} setBooks={setBooks} />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App;
