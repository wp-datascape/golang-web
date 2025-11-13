package golangweb

import (
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TemplateDataMap(w http.ResponseWriter, r *http.Request) {
	t:= template.Must(template.ParseFiles("./templates/data.gohtml"))
	t.ExecuteTemplate(w, "data.gohtml", map[string]interface{}{
		"Title": "Template Data Map",
		"Name": "Tyo",
	})
}

func TestTemplateMap(t *testing.T){
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()

	TemplateDataMap(recorder, request)

	body, _ := io.ReadAll(recorder.Result().Body)
	println(string(body))
}

type Page struct {
	Title string
	Name string
	Address Address
}

type Address struct {
	Street string
}


func TemplateDataStruct(w http.ResponseWriter, r *http.Request) {
		t:= template.Must(template.ParseFiles("./templates/data.gohtml"))
	t.ExecuteTemplate(w, "data.gohtml", Page{
		Title: "Template Data Map",
		Name: "Tyo",
		Address: Address{
			Street: "Street Example",
			},
	})
}

func TestTemplateDataStruct(t *testing.T){
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()

	TemplateDataStruct(recorder, request)

	body, _ := io.ReadAll(recorder.Result().Body)
	println(string(body))
}