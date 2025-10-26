package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type StubPlayerStore struct{
	scores map[string]int
	winCalls []string
}

func (s *StubPlayerStore) GetPlayerScore(name string) int{
	return s.scores[name]
}

func (s *StubPlayerStore) RecordWin(name string) {
	s.scores[name]++
	s.winCalls = append(s.winCalls, name)
}

func newGetScoreRequest(name string) *http.Request{
	req, _ := http.NewRequest(http.MethodGet, "/player/"+name, nil)
	return req
}

func newPostWinRequest(name string) *http.Request{
	req, _ := http.NewRequest(http.MethodPost, "/player/"+name, nil)
	return req
}

func assertResponseBody(t *testing.T, got ,want string){
	t.Helper()
	if got != want {
		t.Errorf("Got %q, Want %q", got, want)
	}
}

func assertStatus(t *testing.T, got, want int){
	t.Helper()
	if got!=want{
		t.Errorf("Did not get the correct status, got %d, want %d", got, want)
	}
}

func TestGetPlayers(t *testing.T){
	store := StubPlayerStore{
		map[string]int{
			"sriram":20,
			"bhanu":10,
		},
		[]string{},
	}
	server := &PlayerServer{Store: &store}
	t.Run("return score of certain sriram", func(t *testing.T) {
		request := newGetScoreRequest("sriram")
		response := httptest.NewRecorder()


		server.ServeHTTP(response, request)
		assertStatus(t,response.Code, http.StatusOK)
		assertResponseBody(t,response.Body.String(),"20")

	})
	t.Run("return score of certain bhanu", func(t *testing.T) {
		request := newGetScoreRequest("bhanu")
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatus(t,response.Code, http.StatusOK)
		assertResponseBody(t,response.Body.String(),"10")
	})

	t.Run("returns 404 on missing players", func(t *testing.T) {
		request := newGetScoreRequest("Apollo")
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatus(t,response.Code, http.StatusNotFound)
	})
}

func TestStoreWins(t *testing.T){
	store := StubPlayerStore{
		map[string]int{},
		[]string{},
	}

	server := &PlayerServer{&store}

	t.Run("returns accepted on Post Request", func(t *testing.T){
		request,_ := http.NewRequest(http.MethodPost, "/player/sriram", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response,request)

		assertStatus(t,response.Code, http.StatusOK)
	})

	t.Run("it records wins when POST", func(t *testing.T) {
		request := newPostWinRequest("bhanu")
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatus(t, response.Code, http.StatusOK)

		if len(store.winCalls) != 2 {
			t.Errorf("got %d calls to RecordWin want %d", len(store.winCalls), 1)
		}
	})
}