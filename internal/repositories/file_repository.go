package repositories

import (
	"encoding/json"
	"os"
	"sync"
)

//был создан как болванка, в ходе разработки было понято, насколько неэффективно и нерационально

type FileRepository struct {
	filePath string
	file     *os.File
	mu       sync.RWMutex
	offset   int64
}

func (fl *FileRepository) SetFilePath(filePath string) {
	fl.filePath = filePath
}

func (fl *FileRepository) CloseFileRepository() {
	fl.file.Close()
}

func (fl *FileRepository) InitStorage() (err error) {
	fl.file, err = os.OpenFile(fl.filePath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	return nil
}

func (fl *FileRepository) CreateRow(entity Entity) error {
	rawData, _ := json.Marshal(&entity)
	fl.mu.Lock()
	defer fl.mu.Unlock()

	fl.file.WriteAt(rawData, fl.offset)
	return nil
}

func (fl *FileRepository) GetRow(id int) (Entity, error) {
	return nil, nil
}

func (fl *FileRepository) UpdateRow(entity Entity) error {
	rawData, _ := json.Marshal(&entity)
	fl.mu.Lock()
	defer fl.mu.Unlock()

	fl.file.WriteAt(rawData, fl.offset)
	return nil
}

func (fl *FileRepository) DeleteRow(entity Entity) error {
	rawData, _ := json.Marshal(&entity)
	fl.mu.Lock()
	defer fl.mu.Unlock()

	fl.file.WriteAt(rawData, fl.offset)
	return nil
}
