package golangweb

import (
	"bytes"
	_ "embed"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func UploadForm(w http.ResponseWriter, r *http.Request) {
	myTemplate.ExecuteTemplate(w, "upload.form.gohtml", nil)
}

func Upload(w http.ResponseWriter, r *http.Request) {
	
	// r.ParseMultipartForm(100 << 20)
file, fileHeader, err := r.FormFile("file")
    if err != nil {
        log.Println("ERROR: Failed to retrieve file from form:", err)
        http.Error(w, "Failed to process file upload.", http.StatusBadRequest)
        return
    }
    defer file.Close()
	
	fileDestination, err := os.Create("./resources/" + fileHeader.Filename)
    if err != nil {
        log.Println("ERROR: Failed to create destination file:", err)
        http.Error(w, "Failed to save file on server.", http.StatusInternalServerError)
        return
    }
    defer fileDestination.Close()
	
	if _, err = io.Copy(fileDestination, file); err != nil {
        log.Println("ERROR: Failed to copy file content:", err)
        http.Error(w, "Failed to complete file transfer.", http.StatusInternalServerError)
        return
    }

    name := r.PostFormValue("name")
    
    data := map[string]interface{}{
        "Name": name,
        "File": "/static/" + fileHeader.Filename,
    }

    if err := myTemplate.ExecuteTemplate(w, "upload.success.gohtml", data); err != nil {
        log.Println("ERROR rendering template:", err) 
        http.Error(w, "Upload successful, but failed to display success page.", http.StatusInternalServerError)
    }
}

func TestUpload(t *testing.T){
	mux := http.NewServeMux()
	mux.HandleFunc("/", UploadForm)
	mux.HandleFunc("/upload", Upload)
	mux.Handle("/static/", http.StripPrefix("/static", http.FileServer(http.Dir("./resources"))))
	
	server := http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}

//go:embed resources/2.jpg
var uploadFileTest []byte
func TestTemplateUpload(t *testing.T){
	body:= new(bytes.Buffer)
	writer:= multipart.NewWriter(body)
	writer.WriteField("name", "Tyo")
	file,_ := writer.CreateFormFile("file", "CONTOHUPLOAD.png")
	file.Write(uploadFileTest)
	writer.Close()

	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080", body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()

	Upload(recorder, request)

	bodyResponse, _ := io.ReadAll(recorder.Result().Body)
	println(string(bodyResponse))
}
