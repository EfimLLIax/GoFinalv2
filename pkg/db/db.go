package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var DataBase *sql.DB

// структура задачи
type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

const schema = `
	CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(256) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
	);
	CREATE INDEX IF NOT EXISTS scheduler_date ON scheduler (date);
`

func Init() error {

	var install bool
	dbFile := "scheduler.db"

	_, err := os.Stat(dbFile)
	if err != nil {
		install = true
	}

	DataBase, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	if install == true {
		_, err = DataBase.Exec(schema)
		if err != nil {
			return err
		}
	}
	return nil
}

func AddTask(task Task) (int64, error) {
	res, err := DataBase.Exec("INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)",
		task.Date, task.Title, task.Comment, task.Repeat)

	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func TaskTakeOnID(id string) (Task, error) {
	var t Task
	err := DataBase.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?", id).
		Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		return Task{}, err
	}
	return t, nil
}

func TaskByID(id string) (Task, error) {
	var t Task

	err := DataBase.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?", id).
		Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)

	if err != nil {
		return Task{}, err
	}

	return t, nil
}

func GetTasks(limit int) ([]Task, error) {

	if limit <= 0 {
		return []Task{}, nil
	}

	tasks := make([]Task, 0, limit)

	rows, err := DataBase.Query("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?", limit)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var t Task
		err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func DeleteTask(id string) error {

	res, err := DataBase.Exec("DELETE FROM scheduler WHERE id = ?", id)
	if err != nil {
		return err
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

func UpdateTask(t Task) error {

	res, err := DataBase.Exec("UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?",
		t.Date, t.Title, t.Comment, t.Repeat, t.ID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

func UpdateTaskDate(id string, nextDate string) error {

	res, err := DataBase.Exec("UPDATE scheduler SET date = ? WHERE id = ?", nextDate, id)
	if err != nil {
		return err
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}
