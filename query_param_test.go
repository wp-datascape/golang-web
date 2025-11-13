package golangweb

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func QueryParameter(w http.ResponseWriter, r *http.Request){
	name := r.URL.Query().Get("name")
	if name == "" {
		fmt.Fprint(w, "Hello")
	} else {
		fmt.Fprintf(w, "Hello %s", name)
	}
}

func TestQueryParameter(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080/hello?name=wp", nil)

	recorder := httptest.NewRecorder()

	QueryParameter(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	
	println(string(body))

}

func QueryMultipleParameter(w http.ResponseWriter, r *http.Request){
	first_name := r.URL.Query().Get("first_name")
	last_name := r.URL.Query().Get("last_name")

	fmt.Fprintf(w, "Hello %s %s", first_name, last_name)
}

func TestQueryMultipleParameter(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080/hello?first_name=wp&last_name=datascape", nil)

	recorder := httptest.NewRecorder()

	QueryMultipleParameter(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	
	println(string(body))

}

func ParameterMultipleValue(w http.ResponseWriter, r *http.Request){
	query := r.URL.Query()
	names := query["name"]
	fmt.Fprint(w, strings.Join(names, " "))
}

func TestParameterMultipleValue(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080/hello?name=wp&name=data&name=scape", nil)

	recorder := httptest.NewRecorder()

	ParameterMultipleValue(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	
	println(string(body))

}
