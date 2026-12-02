package mvsv2

import (
	"fmt"
	"time"
)

const (
	SYSTEM_KEY_VERSION     = "version"
	SYSTEM_KEY_CREATED     = "created"
	SYSTEM_KEY_UPDATED     = "updated"
	SYSTEM_KEY_DESCRIPTION = "description"
)

type DBSystem struct {
	Version     string
	Description string
	Created     time.Time
	Updated     time.Time
}

func (m *MVSv2) GetSystem() (DBSystem, error) {
	var result DBSystem

	query := `
		SELECT 
			key, value
		FROM system
	`

	rows, err := m.db.Query(query)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var key string
		var value string

		err := rows.Scan(&key, &value)
		if err != nil {
			return result, err
		}

		if key == SYSTEM_KEY_VERSION {
			result.Version = value
		}

		if key == SYSTEM_KEY_DESCRIPTION {
			result.Description = value
		}

		if key == SYSTEM_KEY_CREATED {
			result.Created, _ = time.Parse(time.RFC3339, value)
		}

		if key == SYSTEM_KEY_UPDATED {
			result.Updated, _ = time.Parse(time.RFC3339, value)
		}

	}

	if err = rows.Err(); err != nil {
		return result, nil
	}
	return result, nil

}

func (m *MVSv2) SetSystem(data DBSystem) error {

	current, err := m.GetSystem()
	if err != nil {
		return err
	}

	// start transaction
	tx, err := m.db.Begin()
	if err != nil {
		return fmt.Errorf("ошибка старта транзакции: %w", err)
	}

	// Гарантируем откат, если возникнет ошибка до Commit()
	defer tx.Rollback()

	// Компилируем SQL-запрос один раз для всей пачки
	query := `
		UPDATE system
		SET value = ?
		WHERE key = ?
	`
	stmt, err := tx.Prepare(query)
	if err != nil {
		return fmt.Errorf("ошибка подготовки запроса: %w", err)
	}
	defer stmt.Close()

	if current.Version != data.Version {
		if _, err := stmt.Exec(data.Version, SYSTEM_KEY_VERSION); err != nil {
			return err
		}
	}

	if current.Created != data.Created {
		if _, err := stmt.Exec(m.formatSystemDate(data.Created), SYSTEM_KEY_CREATED); err != nil {
			return err
		}
	}

	if _, err := stmt.Exec(m.formatSystemDate(time.Now()), SYSTEM_KEY_UPDATED); err != nil {
		return err
	}

	if current.Description != data.Description {
		if _, err := stmt.Exec(data.Description, SYSTEM_KEY_DESCRIPTION); err != nil {
			return err
		}
	}

	// Фиксируем все изменения разом
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("ошибка коммита транзакции: %w", err)
	}

	return nil

}

func (m *MVSv2) seedSystem() error {

	/*
	   INSERT INTO system (key, value)
	   	VALUES
	   		('version', '4'),
	   		('created', '4'),
	   		('updated', '4'),
	   		('description', '')
	   	ON CONFLICT(key) DO NOTHING;
	*/

	// start transaction
	tx, err := m.db.Begin()
	if err != nil {
		return fmt.Errorf("ошибка старта транзакции: %w", err)
	}

	// Гарантируем откат, если возникнет ошибка до Commit()
	defer tx.Rollback()

	// Компилируем SQL-запрос один раз для всей пачки
	query := `
		INSERT INTO system(key, value) 
		VALUES (?,?)
		ON CONFLICT(key) DO NOTHING;
	`
	stmt, err := tx.Prepare(query)
	if err != nil {
		return fmt.Errorf("ошибка подготовки запроса: %w", err)
	}
	defer stmt.Close()

	if _, err := stmt.Exec(SYSTEM_KEY_VERSION, VERSION); err != nil {
		return err
	}

	now := m.formatSystemDate(time.Now())
	if _, err := stmt.Exec(SYSTEM_KEY_CREATED, now); err != nil {
		return err
	}

	if _, err := stmt.Exec(SYSTEM_KEY_UPDATED, now); err != nil {
		return err
	}

	if _, err := stmt.Exec(SYSTEM_KEY_DESCRIPTION, ""); err != nil {
		return err
	}

	// Фиксируем все изменения разом
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("ошибка коммита транзакции: %w", err)
	}

	return nil

}

func (m *MVSv2) formatSystemDate(t time.Time) string {
	return t.Format(time.RFC3339)
}
