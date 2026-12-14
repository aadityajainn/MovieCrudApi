package main

import (
	"fmt"
	"log"
	"net/http"
)

type Movie struct {
	ID       string    `json:"id"`
	Isan     string    `json:"isan"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
}

var movies []Movie

const PORT = ":8000"

func main() {

	r := http.NewServeMux()

	//mock data
	movies = append(movies, Movie{
		ID: "1", Isan: "M1", Title: "Ramayana", Director: &Director{
			Firstname: "Robert",
			Lastname:  "Sew",
		}},
		Movie{
			ID: "2", Isan: "M2", Title: "Doomsday", Director: &Director{
				Firstname: "Raja",
				Lastname:  "Mauli",
			}})

	r.HandleFunc("GET /movies", GetMoviesHandler)
	r.HandleFunc("GET /movies/{id}", GetMoviesByIdHandler)
	r.HandleFunc("POST /movies", CreateMovieHandler)
	r.HandleFunc("PUT /movie/{id}", UpdateMovieHandler)
	r.HandleFunc("DELETE /movie/{id}", DeleteMovieHanlder)

	fmt.Println("Starting server at PORT 8000.....")

	err := http.ListenAndServe(PORT, r)
	if err != nil {
		log.Fatalln("Error starting server : ", err)
	}

}
