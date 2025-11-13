package golangweb

import (
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)
type Name struct {
	Title string
	Name string
	Add Add
}

type Add struct {
	Street string
}

func TemplateActionIf(w http.ResponseWriter, r *http.Request) {
	t:= template.Must(template.ParseFiles("./templates/action-if.gohtml"))
	t.ExecuteTemplate(w, "action-if.gohtml", Name{
		Title: "Template Data Map",
		Name: "Tyo",
		Add : Add {
			Street: "Street Example",
		},
	})
}


func TestTemplateActionIf(t *testing.T){
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()

	TemplateActionIf(recorder, request)

	body, _ := io.ReadAll(recorder.Result().Body)
	println(string(body))
}
 

func TemplateActionComparator(w http.ResponseWriter, r *http.Request) {
	t:= template.Must(template.ParseFiles("./templates/action-comparator.gohtml"))
	t.ExecuteTemplate(w, "action-comparator.gohtml", 
	map[string]interface{}{
		"Title": "Template Action Comparator",
		"FinalValue": 50,
	})
}


func TestTemplateActionComparator(t *testing.T){
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()

	TemplateActionComparator(recorder, request)

	body, _ := io.ReadAll(recorder.Result().Body)
	println(string(body))
}

func TemplateActionRange(w http.ResponseWriter, r *http.Request) {
	t:= template.Must(template.ParseFiles("./templates/action-range.gohtml"))
	t.ExecuteTemplate(w, "action-range.gohtml", 
	map[string]interface{}{
		"Title": "Template Action Range",
		"Hobbies": []string{
			"Game", "Read", "Code",
		},
	})
}


func TestTemplateActionRange(t *testing.T){
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()

	TemplateActionRange(recorder, request)

	body, _ := io.ReadAll(recorder.Result().Body)
	println(string(body))
}
 

func TemplateActionWith(w http.ResponseWriter, r *http.Request) {
	t:= template.Must(template.ParseFiles("./templates/action-with.gohtml"))
	t.ExecuteTemplate(w, "action-with.gohtml", 
	map[string]interface{}{
		"Title": "Template Action With",
		"Name" : "Tyo",
		"Address": map[string]interface{}{
			"Street": "Street Example",
			"City": "City Example",
		},
	})
}


func TestTemplateActionWith(t *testing.T){
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()

	TemplateActionWith(recorder, request)

	body, _ := io.ReadAll(recorder.Result().Body)
	println(string(body))
}