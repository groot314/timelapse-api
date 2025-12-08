package photos

import (
	"io"
	"os"
	"path/filepath"
)

type Service interface {
	SavePhotos(files []FileUpload) error
}

type svc struct {
	UploadDir string
}

func NewService() Service {
	return &svc{
		UploadDir: "./uploads",
	}
}

type FileUpload struct {
	Filename string
	Data     io.ReadCloser
}

func (s *svc) SavePhotos(files []FileUpload) error {
	for _, f := range files {
		dstPath := filepath.Join(s.UploadDir, f.Filename)

		dst, err := os.Create(dstPath)
		if err != nil {
			return err
		}

		_, err = io.Copy(dst, f.Data)
		dst.Close()
		f.Data.Close()

		if err != nil {
			return err
		}
	}

	return nil
}
