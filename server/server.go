package server

import (
	"fmt"
	"net/http"
	"strings"
)

type PlayerStore interface{
	GetPlayerScore(name string) int
	RecordWin(name string) 
}

type PlayerServer struct{
	Store PlayerStore
}

func (ps *PlayerServer) ServeHTTP(w http.ResponseWriter, r *http.Request){
	switch r.Method{
	case http.MethodGet:
		ps.showScore(w,r)
	case http.MethodPost:
		ps.processWin(w,r)
	}
}

func (ps *PlayerServer) processWin(w http.ResponseWriter, r *http.Request){
	player := strings.TrimPrefix(r.URL.Path, "/player/")
	w.WriteHeader(http.StatusOK)
	ps.Store.RecordWin(player)
}
func (ps *PlayerServer) showScore(w http.ResponseWriter, r *http.Request){
	player := strings.TrimPrefix(r.URL.Path, "/player/")


	score := ps.Store.GetPlayerScore(player)

	if score == 0{
		w.WriteHeader(http.StatusNotFound)
	}
	fmt.Fprint(w, ps.Store.GetPlayerScore(player))
}

func getPlayerScore(player string)string{
	var score string 
	switch player{
	case "sriram":
		score = "20"
	case "bhanu":
		score = "10"
	default:
		score = ""
	}
	return score
}