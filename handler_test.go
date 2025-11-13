package golangweb

import (
	"fmt"
	"net/http"
	"testing"
)

func TestHandler(t *testing.T) {
	var handler http.HandlerFunc = func(writer http.ResponseWriter, request *http.Request) {
		//logic web
	fmt.Fprint(writer,"Hello")
	}


server:=http.Server{
	Addr: "localhost:8080",
	Handler: handler,
}

err:=server.ListenAndServe()
if err != nil {
	panic(err)
}
}


func TestServerMux(t *testing.T) {
	mux:=http.NewServeMux()
	mux.HandleFunc("/", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer,"Hello World")
	})
	mux.HandleFunc("/hi", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer,"Hi")
	})
		mux.HandleFunc("/images/", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer,"images")
	})
	mux.HandleFunc("/images/thumbnails/", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer,"thumbnails")
	})

	server:=http.Server{
		Addr: "localhost:8080",
		Handler: mux,
	}

	err:=server.ListenAndServe()
	if err != nil {
		panic(err)
	}

}


func TestRequest(t *testing.T) {
	var handler http.HandlerFunc = func(writer http.ResponseWriter, request *http.Request) {
		//logic web
	fmt.Fprintln(writer, request.Method)
	fmt.Fprintln(writer, request.RequestURI)
	}


server:=http.Server{
	Addr: "localhost:8080",
	Handler: handler,
}

err:=server.ListenAndServe()
if err != nil {
	panic(err)
}
}