package filemgr

import (
	"mime/multipart"
)

func SaveLoopFile(file multipart.File, header *multipart.FileHeader, entity EntityType, picType PictureType) (string, error) {
	defer file.Close()
	filename, _, err := saveFileAndProcess(file, header, entity, picType, defaultThumbWidth, "")
	return filename, err
}
