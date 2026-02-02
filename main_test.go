package main

import (
	"database/sql"
	"os"
	"testing"

	_ "modernc.org/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestDB создаёт временную БД для каждого теста и инициализирует таблицу clients
func setupTestDB(t *testing.T) *sql.DB {
	dbFile := "test_" + t.Name() + ".db"
	db, err := sql.Open("sqlite", dbFile)
	require.NoError(t, err, "не удалось открыть базу данных")

	// Создаём таблицу clients
	_, err = db.Exec(`CREATE TABLE clients (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		fio TEXT NOT NULL,
		login TEXT NOT NULL,
		birthday TEXT NOT NULL,
		email TEXT NOT NULL
	)`)
	require.NoError(t, err, "не удалось создать таблицу clients")

	// Для тестов выборки добавляем тестовую запись с ID=1
	if t.Name() == "TestSelectClientWhenOk" || t.Name() == "TestSelectClientWhenNoClient" {
		_, err = db.Exec(
			"INSERT INTO clients (id, fio, login, birthday, email) VALUES (?, ?, ?, ?, ?)",
			1, "Test User", "testuser", "19900101", "test@example.com",
		)
		require.NoError(t, err, "не удалось вставить тестовые данные")
	}

	// Автоматическая очистка после завершения теста
	t.Cleanup(func() {
		db.Close()
		os.Remove(dbFile)
	})

	return db
}

func TestSelectClientWhenOk(t *testing.T) {
	db := setupTestDB(t)
	clientID := 1

	client, err := selectClient(db, clientID)
	require.NoError(t, err, "selectClient должен вернуть nil ошибку для существующего клиента")
	
	assert.Equal(t, clientID, client.ID, "ID клиента должен совпадать с запрашиваемым")
	assert.NotEmpty(t, client.FIO, "поле FIO не должно быть пустым")
	assert.NotEmpty(t, client.Login, "поле Login не должно быть пустым")
	assert.NotEmpty(t, client.Birthday, "поле Birthday не должно быть пустым")
	assert.NotEmpty(t, client.Email, "поле Email не должно быть пустым")
}

func TestSelectClientWhenNoClient(t *testing.T) {
	db := setupTestDB(t)
	clientID := -1

	client, err := selectClient(db, clientID)
	assert.ErrorIs(t, err, sql.ErrNoRows, "selectClient должен вернуть ошибку sql.ErrNoRows для несуществующего клиента")
	
	// Проверяем, что все поля имеют нулевые значения
	assert.Equal(t, 0, client.ID, "ID должен быть 0 для несуществующего клиента")
	assert.Empty(t, client.FIO, "поле FIO должно быть пустым")
	assert.Empty(t, client.Login, "поле Login должно быть пустым")
	assert.Empty(t, client.Birthday, "поле Birthday должно быть пустым")
	assert.Empty(t, client.Email, "поле Email должно быть пустым")
}

func TestInsertClientThenSelectAndCheck(t *testing.T) {
	db := setupTestDB(t)

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	require.NoError(t, err, "insertClient должен вернуть nil ошибку")
	assert.NotZero(t, id, "идентификатор новой записи не должен быть нулевым")

	// Обновляем ID в исходном объекте для сравнения
	cl.ID = id

	selectedClient, err := selectClient(db, id)
	require.NoError(t, err, "selectClient должен вернуть nil ошибку после вставки")

	// Проверяем соответствие всех полей
	assert.Equal(t, cl.ID, selectedClient.ID, "ID должен совпадать")
	assert.Equal(t, cl.FIO, selectedClient.FIO, "FIO должен совпадать")
	assert.Equal(t, cl.Login, selectedClient.Login, "Login должен совпадать")
	assert.Equal(t, cl.Birthday, selectedClient.Birthday, "Birthday должен совпадать")
	assert.Equal(t, cl.Email, selectedClient.Email, "Email должен совпадать")
}

func TestInsertClientDeleteClientThenCheck(t *testing.T) {
	db := setupTestDB(t)

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	require.NoError(t, err, "insertClient должен вернуть nil ошибку")
	assert.NotZero(t, id, "идентификатор новой записи не должен быть нулевым")

	// Проверяем, что запись существует
	_, err = selectClient(db, id)
	require.NoError(t, err, "запись должна существовать после вставки")

	// Удаляем запись
	err = deleteClient(db, id)
	require.NoError(t, err, "deleteClient должен вернуть nil ошибку")

	// Проверяем, что запись удалена
	deletedClient, err := selectClient(db, id)
	assert.ErrorIs(t, err, sql.ErrNoRows, "selectClient должен вернуть ошибку sql.ErrNoRows после удаления")
	
	// Дополнительная проверка полей удалённой записи
	assert.Equal(t, 0, deletedClient.ID, "ID должен быть 0 после удаления")
}