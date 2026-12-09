package controllers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

func TestParams(w http.ResponseWriter, r *http.Request) {
	params := r.PathValue("params")

	_, err := w.Write([]byte("Your params is: " + params))

	if err != nil {
		panic(err)
	}
}

func TestHeaders(w http.ResponseWriter, r *http.Request) {
	header := r.Header.Get("Test")

	_, err := w.Write([]byte("The value of the header is: " + header))

	if err != nil {
		panic(err)
	}
}

func TestMid(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Test middleware"))

	if err != nil {
		panic(err)
	}

	carry := r.Context().Value("test").(string)

	log.Println(carry)
}

func TestJSONBody(w http.ResponseWriter, r *http.Request) {
	type Req struct {
		Name string `json:"name"`
		Id   int    `json:"id"`
	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		panic(err)
	}

	var req Req

	err = json.Unmarshal(body, &req)

	if err != nil {
		panic(err)
	}

	log.Println(req)
}
