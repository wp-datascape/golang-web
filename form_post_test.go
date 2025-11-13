package golangweb

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func FormPost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		panic(err)
	}

	firs_name := r.PostForm.Get("first_name")
	last_name := r.PostForm.Get("last_name")

fmt.Fprintf(w, "Hello %s %s", firs_name, last_name)

}

func TestFormPost(t *testing.T) {
	requestBody := strings.NewReader("first_name=wp&last_name=datascape")
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080", requestBody)
	request.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	recorder := httptest.NewRecorder()

	FormPost(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
}
	
