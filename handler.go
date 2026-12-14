package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
)

/*
Order of a response :

http.header
write header //this function write the headers now nothing is changed
response body

*/

func GetMoviesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(movies) //this will return the movies in json format on the browser

}

func GetMoviesByIdHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	id := r.PathValue("id")

	for _, movie := range movies {
		if movie.ID == id {
			json.NewEncoder(w).Encode(movie)
			return
		}
	}
	//encoding to json

}

func CreateMovieHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie) //we will got it as json
	movie.ID = strconv.Itoa(rand.Intn(10))
	movies = append(movies, movie)

	json.NewEncoder(w).Encode(movie)

}

func UpdateMovieHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	id := r.PathValue("Id")

	for idx, item := range movies {
		if id == item.ID {
			movies = append(movies[:idx], movies[idx+1:]...)
		} //deleted till here
	}

	var movie Movie
	json.NewDecoder(r.Body).Decode(&movie)
	movie.ID = id

	movies = append(movies, movie)
	json.NewEncoder(w).Encode(movie)

}

func DeleteMovieHanlder(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)

	id := r.PathValue("Id")

	for i, movie := range movies {
		if movie.ID == id {
			movies = append(movies[:i], movies[i+1:]...)
			fmt.Fprintln(w, "Movie Deleted")
			break
		}
	}
	json.NewEncoder(w).Encode(movies)

}
