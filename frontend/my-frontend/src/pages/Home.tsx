import { useDebugValue, useEffect, useState } from "react";
import type { Book } from "../Interfaces/BookInterface";
import { getBooks } from "../services/bookservice";
import BookCard from "../components/BookCard";

interface HomeProps{
    books: Book[];
    setBooks: (books: Book[]) => void
}

function Home({books, setBooks}:HomeProps){

    useEffect(() => {
        const controller = new AbortController();

        const fetchData = async () => {
            try {
                const data = await getBooks();
                setBooks(data)
            } catch (err: unknown) {
                if (err instanceof Error) {
                    console.error("Laden fehlgeschlagen", err)
                }
            }
        };

        fetchData();

        return () => controller.abort();
    }, []);

    return (
        <div>
            <h1>Bücherliste</h1>
            <BookCard books={books}></BookCard>
        </div>
    )
}

export default Home