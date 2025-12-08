package photos

import (
	"fmt"
	"net/http"
)

type handler struct {
	service Service
}

func NewHanlder(svc Service) handler {
	return handler{
		service: svc,
	}
}

func (h *handler) PostPhotosHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	formFiles := r.MultipartForm.File["photos"]
	if len(formFiles) == 0 {
		http.Error(w, "No files uploaded", http.StatusBadRequest)
		return
	}

	var files []FileUpload

	for _, fh := range formFiles {
		file, err := fh.Open()
		if err != nil {
			http.Error(w, "Error opening file", http.StatusInternalServerError)
			return
		}
		files = append(files, FileUpload{
			Filename: fh.Filename,
			Data:     file,
		})
	}

	err = h.service.SavePhotos(files)
	if err != nil {
		http.Error(w, "Error saving files", http.StatusInternalServerError)
		return
	}

	fmt.Fprint(w, "Upload successful!")
}
