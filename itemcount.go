package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "cat cat dog dog dog dog rat"

	words := strings.Fields(text)     // slice of words
	wordcount := make(map[string]int) // map for counting

	for _, w := range words {
		wordcount[w]++
	}

	for w, c := range wordcount {
		fmt.Println(w, c)
	}
}


package main

import (
	"fmt"
	"net/http"
	"io"
	"strconv"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("pong"))
}
func queryhandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Guest"
	}
	fmt.Fprintf(w, "Hello, %s!\n", name)
}
func TextCounter(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		fmt.Fprintln(w, "send a post request and a text to be counted")
		return
	}
	if r.Method == "POST" {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body",http.StatusInternalServerError)
		}
		count := len(data)
		fmt.Fprintln(w,count)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}
func calculatenumber(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET"{
		http.Error(w, "method not allowed",http.StatusMethodNotAllowed)
		return
	}
	op := r.URL.Query().Get("op")
	astr := r.URL.Query().Get("a")
	bstr := r.URL.Query().Get("b")

	a, err := strconv.Atoi(astr)
	if err != nil {
		http.Error(w, "invalid value for a", http.StatusBadRequest)
		return
	}
	b, err := strconv.Atoi(bstr)
	if err != nil {
		http.Error(w, "invalid value for b", http.StatusBadRequest)
		return
	}
	var result int

	if op == "add" {
		result = a + b
	}else if op == "subtraction"{
		result = a - b 
	}else if op == "multiplication" {
		result = a * b
	}else{
		fmt.Fprintf(w, "result: %d\n", result)
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}
func main() {
	http.HandleFunc("/ping", homeHandler)
	http.HandleFunc("/hello", queryhandler)
	http.HandleFunc("/count", TextCounter)
	http.HandleFunc("/calculate", calculatenumber)
	http.ListenAndServe(":8080", nil)
}
