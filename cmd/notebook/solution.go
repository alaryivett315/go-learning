package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/manifoldco/promptui"
)

var options = map[string]string{
	"new":            "Создать заметку",
	"list":           "Все заметки",
	"back":           "Назад",
	"exit":           "Выйти",
	"delete":         "Удалить",
	"edit":           "Редактировать",
	"return_to_list": "Вернуться к списку",
	"main_menu":      "В главное меню",
	"yes":            "Да",
	"no":             "Нет",
}

var dirPath = "docs"

func runNotebook() {
	createDirError := os.MkdirAll(dirPath, 0755)
	if createDirError != nil {
		fmt.Println("Ошибка создания папки для заметок: ", createDirError)
		return
	}

	setupSignalHandler()
	createMainMenu()
}

func setupSignalHandler() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		fmt.Println("Завершение работы")
		os.Exit(0)
	}()
}

func selectOption(label string, items []string, selectedOptionChan chan string) {
	labelText := label
	if label == "" {
		labelText = "Выберите действие"
	}

	prompt := promptui.Select{
		Label: labelText,
		Items: items,
		Size:  4,
	}

	_, result, err := prompt.Run()
	if err != nil {
		fmt.Printf("Ошибка ввода: %v\n", err)
		return
	}

	selectedOptionChan <- result
}

func createMainMenu() {
	selectedOptionChan := make(chan string)
	defer close(selectedOptionChan)

	go selectOption(
		"",
		[]string{
			options["new"],
			options["list"],
			options["exit"],
		},
		selectedOptionChan,
	)

	selectedOption := <-selectedOptionChan

	switch selectedOption {
	case options["new"]:
		createNewNote()
	case options["list"]:
		showNotesList()
	case options["exit"]:

	}
}

// #region create note
func createNewNote() {
	noteName := getInputValue("Введите название заметки (можно оставить пустым)")
	noteText := getInputValue("Введите текст заметки (оставьте пустым, чтобы вернуться назад)")

	if noteText != "" {
		saveNote(noteName, noteText, true)
	}

	createMainMenu()
}

func getInputValue(label string) string {
	os.Stdout.Sync()

	fmt.Println(label + ":")

	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}

	return ""
}

func saveNote(noteName string, noteText string, isNewNote bool) {
	filename := strings.TrimSpace(noteName)

	if filename == "" {
		filesCount := getFilesCount()

		filename = "note" + strconv.Itoa(filesCount+1)

		for isNoteExists(filename) {
			filesCount++

			filename = "note" + strconv.Itoa(filesCount+1)
		}
	} else {
		if isNewNote {
			for isNoteExists(filename) {
				filename = filename + "_"
			}
		}
	}

	filepath := filepath.Join(dirPath, filename+".txt")

	err := os.WriteFile(filepath, []byte(noteText), 0644)

	if err != nil {
		fmt.Println("Ошибка при сохранении заметки: ", err)
	} else {
		fmt.Println("Заметка сохранена")
	}
}

func isNoteExists(noteName string) bool {
	notePath := filepath.Join(dirPath, noteName+".txt")

	_, err := os.Stat(notePath)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
	}

	return true
}

func getFilesCount() int {
	files, err := os.ReadDir(dirPath)

	count := 0
	if err == nil {
		for _, file := range files {
			if !file.IsDir() {
				count++
			}
		}
	}

	return count
}

// #region show list
func showNotesList() {
	filesNames := getFilesNames()

	selectedOptionChan := make(chan string)
	defer close(selectedOptionChan)

	go selectOption(
		"",
		append(filesNames, options["main_menu"]),
		selectedOptionChan,
	)

	selectedOption := <-selectedOptionChan

	if selectedOption == options["main_menu"] {
		createMainMenu()
	} else {
		openNote(selectedOption)
	}
}

func getFilesNames() []string {
	files, err := os.ReadDir(dirPath)

	filesNames := []string{}
	if err == nil {
		for _, file := range files {
			if !file.IsDir() {
				filesNames = append(filesNames, strings.TrimSuffix(file.Name(), ".txt"))
			}
		}
	}

	return filesNames
}

func openNote(noteName string) {
	noteText, err := readNote(noteName)
	if err != nil {
		fmt.Println("Ошибка при чтении заметки: ", err)

		showNotesList()
	}

	fmt.Println("Заметка '" + noteName + "': ")
	fmt.Println(noteText)

	selectedOptionChan := make(chan string)
	defer close(selectedOptionChan)
	go selectOption(
		"",
		[]string{
			options["edit"],
			options["delete"],
			options["return_to_list"],
		},
		selectedOptionChan,
	)

	selectedOption := <-selectedOptionChan

	switch selectedOption {
	case options["edit"]:
		editNote(noteName, noteText)
	case options["delete"]:
		deleteNote(noteName)
	case options["return_to_list"]:
		showNotesList()
	}
}

// #region edit note
func editNote(noteName string, noteText string) {
	prompt := promptui.Prompt{
		Label:     "Редактирование заметки '" + strings.TrimSuffix(noteName, ".txt") + "'",
		Default:   noteText,
		AllowEdit: true,
	}

	newNoteText, err := prompt.Run()
	if err != nil {
		fmt.Println("Ошибка редактирования заметки: ", err)
		return
	}

	if newNoteText == "" {
		selectedOptionChan := make(chan string)
		defer close(selectedOptionChan)

		go selectOption(
			"Текст заметки не может быть пустым. Удалить заметку?",
			[]string{
				options["delete"],
				options["return_to_list"],
			},
			selectedOptionChan,
		)

		selectedOption := <-selectedOptionChan

		if selectedOption == options["delete"] {
			deleteNote(noteName)
		}
	} else {
		saveNote(noteName, newNoteText, false)
	}

	showNotesList()
}

func readNote(noteName string) (string, error) {
	content, err := os.ReadFile(filepath.Join(dirPath, noteName+".txt"))

	noteContent := ""
	if err == nil {
		noteContent = string(content)
	}

	return noteContent, err
}

// #region delete note
func deleteNote(noteName string) {
	selectedOptionChan := make(chan string)
	defer close(selectedOptionChan)

	go selectOption(
		"Вы уверены, что хотите удалить заметку?",
		[]string{
			options["yes"],
			options["no"],
		},
		selectedOptionChan,
	)

	selectedOption := <-selectedOptionChan

	if selectedOption == options["no"] {
		openNote(noteName)
		return
	}

	err := os.Remove(filepath.Join(dirPath, noteName+".txt"))
	if err != nil {
		fmt.Println("Ошибка удаления заметки: ", err)
	}

	showNotesList()
}
