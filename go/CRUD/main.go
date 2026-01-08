package main
import(
	"fmt"
	"github.com/gorilla/mux"
)
type Movie struct{
	ID string `json: "id"`
	Isbn string `json: "isbn"`
	Title string `json:"Title"`
	Director * Director `json:"director"`
}
type Director struct{
	FirstName string `json :"FirstName"`
	Lastname string `json:"LastName"`


}
var Movie[] Movie
func main(){
	r := mux.NewRouter()
	r.HandleFunc("/movies",getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}",getMovies).Method("GET")
	r.HandleFunc("/movies",createMovie).Method("POST")
	r.HandleFunc("/movies/{id}",updateMovie).Method("PUT")
	r.HandleFunc("movies/{id}",deleteMovie).Method("DELETE")
}