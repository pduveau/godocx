package docx

import "os"

func fileToByte(fileName string) ([]byte, error) {
	f, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	fileInfo, err := f.Stat()
	if err != nil {
		return nil, err
	}

	fileBytes := make([]byte, fileInfo.Size())
	_, err = f.Read(fileBytes)

	return fileBytes, nil
}
