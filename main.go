 import {
	"net/http"
	"github.com/gin-gonic/gin"
	"error"
 }

 type book struct {
	ID	 string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	quantity   int    `json:"quantity"`
 }

 var books = []book{
	{ID: "1", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", quantity: 5},
	{ID: "2", Title: "To Kill a Mockingbird", Author: "Harper Lee", quantity: 3},
	{ID: "3", Title: "1984", Author: "George Orwell", quantity: 7},
 }

func getBooks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, books)
}

 func main() {
	router := gin.Default()
	router.GET("/books", getBooks)
	router.GET("/books/:id", getBookByID)
	router.POST("/books", createBook)
	router.PUT("/books/:id", updateBook)
	router.Run("localhost:8080")
 }