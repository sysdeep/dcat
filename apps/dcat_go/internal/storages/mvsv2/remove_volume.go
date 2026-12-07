package mvsv2

import "fmt"

func (mvs *MVSv2) RemoveVolume(volID int) error {

	// Открываем транзакцию
	tx, err := mvs.db.Begin()
	if err != nil {
		return fmt.Errorf("ошибка старта транзакции: %w", err)
	}
	// Гарантируем откат, если возникнет ошибка до Commit()
	defer tx.Rollback()

	// Компилируем SQL-запрос один раз для всей пачки
	stmtVol, err := tx.Prepare(`
		DELETE from volumes WHERE id=?;
	`)
	if err != nil {
		return fmt.Errorf("ошибка подготовки запроса: %w", err)
	}
	defer stmtVol.Close()

	stmtFiles, err := tx.Prepare(`
		DELETE from files WHERE volume_id=?;
	`)
	if err != nil {
		return fmt.Errorf("ошибка подготовки запроса: %w", err)
	}
	defer stmtFiles.Close()

	if _, err := stmtVol.Exec(volID); err != nil {
		return fmt.Errorf("ошибка выполнения запроса: %w", err)
	}

	if _, err := stmtFiles.Exec(volID); err != nil {
		return fmt.Errorf("ошибка выполнения запроса: %w", err)
	}

	// Фиксируем все изменения разом
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("ошибка коммита транзакции: %w", err)
	}

	return nil

}
