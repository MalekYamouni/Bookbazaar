import type { Book } from "../Interfaces/BookInterface"

type BookCardProps = {
    books: Book[];
}

function BookCard({ books }: BookCardProps) {

    return (
        <div className="book-list">
            {books.map((book) => (
                <div className="book-card" key={book.id}>
                    <h2>{book.name}</h2>
                    <p>Autor: {book.author}</p>
                    <p>Preis: {(book.price / 100).toFixed(2)}€</p>
                    <p>Test</p>
                </ div>
            ))}
        </div>
    )

}

export default BookCard