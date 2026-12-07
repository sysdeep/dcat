package nextapp

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// NOTE: сейчас простой вариант, надо подумать над потоковым
// Scan - простой вариант обхода fs с формированием списка fileRecord
func Scan(root string) ([]FileRecord, error) {

	var err error
	var items []FileRecord

	root = filepath.Clean(root)

	_, err = os.Stat(root)
	if err != nil {
		return items, fmt.Errorf("Error reading directory metadata: %v", err)
	}

	// parent id
	var idCounter int64 = 0

	// parent path -> parent id
	pathToID := make(map[string]int64)
	pathToID[root] = idCounter

	// walk
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {

		// Ошибка доступа к файлу/папке (например, нет прав)
		if err != nil {
			// TODO
			//
			// fmt.Printf("Ошибка доступа к %s: %v\n", path, err)
			// return err // Возврат ошибки прервет весь обход
			return nil
		}

		// Пропускаем сам корень, мы его добавили вручную
		if path == root {
			return nil
		}

		// Вычисляем путь родителя
		parentDir := filepath.Dir(path)
		parentID, exists := pathToID[parentDir]
		if !exists {
			return fmt.Errorf("родительский ID не найден для: %s", path)
		}

		ftype := FTYPE_FILE
		if d.IsDir() {
			ftype = FTYPE_DIR
		}

		fileInfo, err := d.Info()
		if err != nil {
			return err
		}

		// make file record
		item := FileRecord{
			ID:       idCounter,
			ParentID: parentID,
			Name:     d.Name(),
			FType:    ftype,
			Size:     fileInfo.Size(),
			CTime:    fileInfo.ModTime(),
		}
		items = append(items, item)

		// Если это папка, запоминаем её ID для будущих детей
		if d.IsDir() {
			pathToID[path] = idCounter
		}

		idCounter++

		// nil означает "продолжить обход"
		return nil
	})

	return items, nil
}
