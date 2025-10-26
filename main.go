package  main

import (
	"log"
	"net/http"

	server "github.com/RVSNS/go-http/server"
)

type InMemoryPlayStore struct{}

func (i *InMemoryPlayStore) GetPlayerScore(name string) int{
	return 123
}

func (i *InMemoryPlayStore) RecordWin(name string){
	return
}

func main() {
	

	srv := &server.PlayerServer{Store: &InMemoryPlayStore{}}
	log.Fatal(http.ListenAndServe(":5000", srv))
}
