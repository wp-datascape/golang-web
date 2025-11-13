package golangweb

import (
	"fmt"
	"net/http"
	"testing"
)

type LogMiddleWare struct {
	Handler http.Handler
}

func (middleware *LogMiddleWare) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Before Request")
	middleware.Handler.ServeHTTP(w, r)
	fmt.Println("After Request")
}

type ErrorHandler struct {
	Handler http.Handler
}

func (errorHandler *ErrorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func(){
		err:= recover()
		if err != nil {
			fmt.Println("Terjadi Error")
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "Error : %s", err)
		}
	}()
	errorHandler.Handler.ServeHTTP(w, r)
	
}


func TestMiddleware(t *testing.T){
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Handler Executed")
		fmt.Fprint(w, "Hello Middleware")
	})
	mux.HandleFunc("/foo", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Foo Executed")
		fmt.Fprint(w, "Hello Foo")
	})
	mux.HandleFunc("/panic", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Handler Executed")
		panic("Ups")
	})

	logMiddleWare := &LogMiddleWare{
		Handler: mux,
	}
	 
	errorHandler := &ErrorHandler{
		Handler: logMiddleWare,
	}


	server := http.Server{
		Addr:    "localhost:8080",
		Handler: errorHandler,
	}
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}

}