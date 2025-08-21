import {type Book } from "../Interfaces/BookInterface";

const API_URL = "http://localhost:8080/books"

export const getBooks = async (): Promise<Book[]> => {
    const res = await fetch(API_URL)
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    return res.json();
}