package main

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Author string `json:"author"`
	Price  int    `json:"price"`
}

var books = []Book{
	{ID: 1, Name: "Harry Potter", Author: "J.K Rowling", Price: 3050},
	{ID: 2, Name: "Simpson", Author: "Dereck Kraig", Price: 2520},
	{ID: 3, Name: "Spongebob", Author: "Nickelodeon", Price: 1999},
	{ID: 4, Name: "Biene Maya", Author: "Niklas Pimpers", Price: 899},
}

func main() {
	r := gin.Default()

	r.GET("/books", func(ctx *gin.Context) {
		// für den Zugriff von überall
		ctx.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		ctx.JSON(200, books)
	})

	r.POST("books", func(ctx *gin.Context) {
		var newBook Book

		if err := ctx.BindJSON(&newBook); err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}

		newBook.ID = len(books) + 1

		books = append(books, newBook)

		ctx.JSON(200, gin.H{"message": "Buch erfolgreich hinzugefügt", "book": newBook})
	})

	r.PUT("/books/:id", func(ctx *gin.Context) {
		idParam := ctx.Param("id")
		id, err := strconv.Atoi(idParam)

		if err != nil {
			ctx.JSON(400, gin.H{"error": "ungültige ID"})
			return
		}

		var updatedBook Book

		if err := ctx.BindJSON(&updatedBook); err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}

		for i := range books {
			if id == books[i].ID {
				books[i].Author = updatedBook.Author
				books[i].Name = updatedBook.Name
				books[i].Price = updatedBook.Price
				ctx.JSON(200, gin.H{"message": "Buch wurde geupdatet", "book": books[i]})
				return
			}
		}

		ctx.JSON(404, gin.H{"error": "Buch wurde nicht gefunden"})
	})

	r.DELETE("/books/:id", func(ctx *gin.Context) {
		idParam := ctx.Param("id")
		id, err := strconv.Atoi(idParam)

		if err != nil {
			ctx.JSON(400, gin.H{"error": "ungültige ID"})
			return
		}

		for i, book := range books {
			if book.ID == id {
				books = append(books[:i], books[i+1:]...)
				ctx.JSON(200, gin.H{"message": "Buch wurde erfolgreich gelöscht", "book": book})
				return
			}
		}

		ctx.JSON(404, gin.H{"error": "Buch nicht gefunden"})

	})

	r.Run()
}
